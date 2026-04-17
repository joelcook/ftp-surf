# 13 · Computer Vision, ML, and the Human-in-the-Loop Feedback

How to extend the forecast system with computer vision on the Surfline (or public) webcam feed, machine learning on accumulated session data, and a three-way reconciliation loop between the physics model, the vision model, and the human (you).

This is where the project graduates from "hand-tuned scoring function" to "adaptive forecast system that learns the break over time."

## The three rating sources

The full system has three independent sources of truth about wave quality:

| Source | Strength | Weakness |
|---|---|---|
| **Physics model** (files 03–10) | Forecasts hours to days ahead; interpretable; no data required | Hand-tuned; blind to real-time conditions; can't see the break |
| **Computer vision model** (this file) | Sees the actual current conditions; no human effort needed once running | Only works in real time; can't forecast; blind to wind/tide/swell data |
| **Human rating** (you, post-session) | Ground truth for everything; captures intangibles | Slow, subjective, expensive to collect |

These are **complementary**, not redundant. The physics model forecasts. The CV model nowcasts. The human validates both. Each is strongest where the others are weakest.

## Quick terminology correction

You asked about "reinforcement learning" — let me clarify where that actually fits before building the rest:

**RL (reinforcement learning)** is for problems where an agent takes actions in an environment and gets delayed rewards. It's the right tool for game-playing, robotics, and recommendation systems where actions change future states.

**Supervised learning** is for problems where you have inputs and desired outputs, and you want to learn a mapping. It's the right tool when you have labeled training data (e.g., "here are the conditions, here's the actual rating").

**The core of what you're describing is supervised learning, not RL.** You have inputs (swell/wind/tide + CV features), labels (your ratings), and want to predict labels from inputs. That's regression. RL would be wildly overcomplicated for this.

**Where RL/bandits actually fit** (covered at the end of this document):
1. Deciding when to notify you about a swell window (explore vs. exploit)
2. Recommending which peak to surf on a given day (contextual bandit)
3. Active learning: choosing which sessions to ask you to rate in detail (uncertainty sampling — technically not RL, but adjacent)

For the main rating pipeline, supervised learning + computer vision is the correct stack.

## The computer vision pipeline

The input is the webcam video feed. The output is a set of features that describe the current surf, which can then be combined with the physics model's prediction to produce a final rating.

Primary data source: **Visit St. Lucie surf cam** at https://visitstlucie.com/fort-pierce-inlet-webcam-surf/. Capture at 1-minute intervals or continuous stream if available. A 30-day rolling buffer of recordings is the base dataset.

### Phase 1: Signal-processing features (no ML required)

Start here. These can be extracted with OpenCV and basic Fourier analysis, no training data needed.

#### Wave period and count
- Draw a horizontal analysis line across the wave-breaking zone (fixed pixel row in the video)
- Sample the pixel intensity along this line over time
- Bright pixels correspond to whitewater (breaking waves)
- Fourier transform of the intensity time series → dominant period
- Peak count in the time domain → waves per minute

This gives you a direct measurement of **wave period at the break** — which is the single most important current-conditions variable and is the one that generic forecasts get wrong most often because they report offshore buoy period rather than what's actually arriving at the shore.

#### Set frequency and wave grouping
- Low-pass filter the intensity time series to find "envelope" of activity
- Period of the envelope → set frequency (typical Fort Pierce: one notable set every 3–8 minutes)
- Ratio of peak wave height in a set to median height → set factor (is the break consistent or set-dominated?)

#### Wind texture
- Extract pixels from the wave face region (not whitewater)
- Compute texture descriptors (Gabor filter responses, Haralick features, or just variance in a small window)
- High texture variance = windy/choppy surface
- Low texture variance = glassy surface

Calibrate against known wind-speed days to map texture score → apparent wind.

### Phase 2: Object detection with pre-trained models

Use off-the-shelf YOLO (v8, v11, or newer) without fine-tuning.

#### Surfer detection
- Standard YOLO person class detects surfers in the water
- Count of surfers over time → lineup size (proxy for crowd)
- Tracking surfers across frames → rides per surfer (proxy for wave availability)

#### Wave detection (instance segmentation)
- YOLO instance segmentation on breaking waves
- Or use **SAM2 (Segment Anything Model 2)** for zero-shot wave segmentation
- Bounding-box coverage of breaking waves per frame → surf activity level
- Spatial distribution of breaks → which peaks are working (First Peak region vs. Second Peak region vs. OK Signs region)

### Phase 3: Wave height estimation

The hard one, but tractable.

#### Approach A: Surfer as scale reference
- When a surfer is standing on a board, they provide a known reference height (~170 cm person + 40 cm body above water = ~210 cm above water surface)
- Detected wave crest height relative to a surfer in similar pixel-depth position → wave height in absolute units
- Works best when there are surfers in the lineup; degrades when empty

#### Approach B: Fixed-reference photogrammetry
- The jetty rocks and other fixed features provide a permanent scale reference
- Once the camera's intrinsic parameters are calibrated (one-time setup), you can convert pixel measurements to real-world distances
- The jetty rock elevation above water also changes with the tide — this gives you an **independent tide height measurement** from the video, which is a useful cross-check

#### Approach C: Temporal motion
- Track the vertical pixel-motion of wave crests as they shoal and break
- Higher waves move through more vertical pixels (because they're taller)
- Combined with known camera geometry, this gives a height estimate

Approaches A and B together, cross-validated, are reasonably accurate (±20% of actual height) which is already better than many field observations.

### Phase 4: Break-quality classification (supervised, needs training data)

This is where you move from "extract features" to "train a model." Binary or multi-class classifier on cropped wave video clips.

#### Classes
- `hollow` — wave pitches forward, barrels
- `crumbling` — wave breaks softly, whitewater down the face
- `closeout` — wave breaks all at once, no peel
- `peel_left` / `peel_right` — cleanly peeling, long face
- `mush` — soft, rolling, no clear break
- `unrideable` — too small, backwashed, disorganized

#### Training approach
1. User rates clipped 10-second video segments (easier than rating a whole session) — this is the active-learning piece
2. Accumulate 500–2,000 labeled clips across conditions
3. Fine-tune a pre-trained video model (e.g., **VideoMAE**, **SlowFast**, or a simple CNN+LSTM) on the labels
4. Inference: classify each wave break in real time

Realistic timeline: 6–12 months of labeling to reach useful accuracy on a break-by-break classifier.

#### Simpler starting point
Rather than full video classification, classify **frame-level features** of the wave face at the moment of breaking:
- Is the face convex (hollow) or concave (crumbling)?
- What's the angle of the wave lip?
- Is there a visible barrel shadow?

These are simpler CV features that can be extracted from single frames and used as inputs to a classic tree-based classifier (XGBoost/LightGBM) with fewer training samples required.

### Phase 5: The "rate this session" CV model

The endgame: the CV model outputs a 0–100 rating of current conditions, trained against your manual ratings.

#### Architecture option 1: Feature aggregator
- Extract all Phase 1–4 features per session (average over 5–15 minutes of video)
- Concatenate into feature vector
- Train XGBoost or neural network to predict your rating
- Pros: interpretable, requires less data, handles missing features gracefully
- Cons: loses temporal detail, caps at human's feature-engineering quality

#### Architecture option 2: End-to-end video model
- Input: 5-minute video clip
- Output: 0–100 rating
- Architecture: video transformer (TimeSformer, VideoMAE, ViViT) fine-tuned on your ratings
- Pros: captures subtle signals humans can't articulate
- Cons: needs 500+ labeled sessions to work well; black box

**Start with option 1, graduate to option 2 after you have enough data.**

## The three-way reconciliation

Once you have physics model + CV model + human rating, here's the feedback loop:

### Normal mode (they agree)
Physics model predicts 65. CV model sees 68. You rate 66. **All three agree → high confidence, system is working.** No learning signal.

### CV disagrees with physics
Physics model predicts 65 (based on good swell/wind/tide). CV model sees 45 (wind texture is bad despite the forecast, or waves aren't breaking cleanly).

**Signal:** real conditions differ from forecast expectations. Possible causes:
- Local weather effect the forecast missed (microburst, fog, local wind eddy)
- Stale input data (forecast is 6 hours old)
- Sandbar state not as expected

Your rating becomes the tiebreaker. If you rate 45, CV model is correct → possibly downgrade the forecast for the next 6 hours and investigate what physics factor went wrong. If you rate 65, physics was right → retrain CV model with this sample.

### Human disagrees with both models
Physics 65, CV 68, you rate 40.

**Signal:** intangibles. Crowd was a zoo. You had a bad paddle. Board didn't work. Or — the models are missing a real physical factor (steep backwash day, shark advisory, something in the water).

Flag this as an outlier. If it recurs, look for the hidden variable.

### CV sees high quality, physics predicts low
Rare but valuable — means there's a factor the physics model isn't capturing. Study the conditions. Update the physics model.

## Training data strategy

The limiting resource is your labeled ratings. Use them efficiently.

### Active learning — ask for ratings that are most informative
Don't request ratings for every session. Request them when:
1. Physics and CV strongly disagree (signal: something interesting is happening)
2. Conditions are unusual (far from the training distribution)
3. The system's forecast confidence is low (high variance across models)

Standard technique: **uncertainty sampling**. After each model update, identify sessions where the predicted rating has highest uncertainty (or where the ensemble predictions have highest variance) and request a rating for those.

### Weak supervision — use Surfline's rating as a noisy label
You can treat Surfline's published rating as a weak label for CV training. It's wrong in many cases (that's why we're doing this project) but it's approximately right most of the time. Train on it, then fine-tune on your actual ratings where they disagree.

This is useful specifically because **you can label thousands of hours of Surfline-rated Fort Pierce video for free** without lifting a finger. The labels are noisy, but volume beats precision for early-stage training.

### Synthetic augmentation
For video models, standard augmentations help: temporal sub-sampling, spatial crops, color jitter, horizontal flips (though be careful — a left-peeling wave flipped becomes a right-peeling wave, which is a different class).

## Where RL actually fits (narrow applications)

Now we can answer the RL question honestly. Three places:

### 1. Notification policy (contextual bandit)
Problem: when should the system notify you about an upcoming swell window? Too often = notification fatigue; too rare = miss good sessions.

Setup:
- **State:** current forecast score, time of day, time since last notification, day of week
- **Actions:** notify / don't notify
- **Reward:** if notified and you surfed, +session_quality; if notified and you didn't surf, -(small penalty); if not notified and you would have loved it (post-session rating was high), -large_penalty

This is a contextual bandit (not full RL — no state transitions beyond the immediate action). Libraries like Vowpal Wabbit or Ray RLlib handle this cleanly.

### 2. Peak recommendation (contextual bandit)
Problem: given the forecast, which of the four peaks should you target?

Setup:
- **Context:** forecast conditions (swell dir, period, size, tide, wind)
- **Actions:** {First Peak, Second Peak, Third Peak, OK Signs}
- **Reward:** session quality at the chosen peak (0–100 rating)

The system learns, over time, that NE swells with high tide are best at Second Peak while E swells at mid tide are best at First Peak — without you having to encode those rules by hand.

### 3. Exploration in the training loop
When you're undecided whether to surf a marginal session, the system can weight your rating more heavily if it explores a condition it hasn't seen much ("you've never surfed at 4 ft ESE / falling tide / post-bypass — go see what happens"). This is multi-armed bandit exploration (Thompson sampling or UCB).

**None of these are required** for the core forecasting. They're useful add-ons once the system is mature.

## Honest limitations

### The webcam will fail
- Night — no useful data
- Fog/rain — low visibility
- Camera downtime — happens
- Camera repositioning — breaks all your fixed-pixel-location assumptions
- Sun glare at certain times of day — washes out water

A robust system must handle each of these gracefully (reduced-confidence score, fall back to physics-only).

### Training data distribution
Your ratings will cluster in a narrow range (most sessions are 30–70; few 90+; few <10). Models trained on this will be poor at extremes, which is where they'd be most valuable. Mitigations:
- Actively seek to rate unusual conditions
- Use Surfline's wider range as noisy labels to anchor the extremes
- Use class-balanced loss functions during training

### Concept drift
The break itself changes. Sandbars migrate seasonally. USACE dredges every few years. Hurricanes reshape the nearshore. A model trained on 2024 data won't automatically apply to 2027. You need:
- A way to detect drift (rolling performance metrics on recent data)
- A retraining schedule (monthly or quarterly)
- A version history so you can roll back if retraining makes it worse

### Compute budget
Video models are expensive. Running a VideoMAE on every 5-minute webcam clip in real time needs real GPU resources. Mitigations:
- Run only on demand (when user opens the app)
- Run at lower frame rates (1 fps is usually enough)
- Use smaller models for real-time, large models for offline retraining

### Webcam rate limits / TOS
Scraping third-party webcams may violate their terms of service. Confirm before deploying. For long-term use, a self-hosted webcam (cheap: a weatherproofed ESP32-CAM or Raspberry Pi with a camera) on public beach access, pointed at the break, sidesteps the issue entirely.

## Practical build order

1. **Webcam ingest pipeline** — capture frames from the public cam, timestamp, store. Basic first. Robustness (reconnect on failure, handle stream changes) comes with iteration.

2. **Phase 1 signal processing** — wave period, count, set frequency, wind texture from pixel time series. No ML. Usable immediately. Validates the pipeline.

3. **Pre-trained object detection** — YOLO for surfer count, wave bounding boxes. Off-the-shelf model; just inference. Gives you real-time crowd and wave-activity metrics.

4. **Feature-based rating model** — gather 30–50 rated sessions with their CV features + physics inputs. Train a simple regression (random forest or XGBoost) predicting your rating. This is your first end-to-end "smart" forecast.

5. **Active-learning loop** — start requesting ratings for uncertain/disagreement cases only.

6. **Break-quality classifier** — once you have 200+ labeled wave clips, train a classifier. Feed its output as a feature to the rating model.

7. **End-to-end video model** — only after you have 500+ rated sessions AND your feature-based model has plateaued. This is the "graduate school" level; not needed for most users.

8. **Bandits** — notification and peak-recommendation bandits once the main model is stable.

## Tools and libraries

| Need | Recommended |
|---|---|
| Video capture | FFmpeg, yt-dlp (for stream URLs), OpenCV |
| Basic CV | OpenCV, scikit-image |
| Object detection | Ultralytics YOLO (v8/v11), or MMDetection |
| Segmentation | SAM2 (Meta), or MMSegmentation |
| Video classification | PyTorchVideo, TorchVideo, Hugging Face Transformers (VideoMAE) |
| Tree models | XGBoost, LightGBM, or sklearn for small data |
| Experiment tracking | Weights & Biases, MLflow |
| Bandits | Vowpal Wabbit, Ray RLlib |
| Serving | FastAPI for the inference endpoint, ONNX Runtime for model deployment |

## The "we together get to a conclusion" piece

What the system actually shows you in the UI:

```
Current rating: 58
  • Physics model predicts: 62 (based on 3.2ft E11 + rising mid tide + 5kt SW)
  • Webcam CV reads: 54 (waves peeling clean but set frequency low)
  • Your last rating at similar conditions: 55

Disagreement: physics is 8 points high
Most likely cause: wave period is longer on paper than the break is actually producing

Want to rate this session? → [sliding scale: 0–100]
```

The transparency of the disagreement is what makes the system trustworthy. Over time, each of the three sources gets better specifically where it was wrong.

## Cross-references

- Physics model the CV is comparing against: [10-forecast-model.md](./10-forecast-model.md)
- Calibration methodology (rating-based coefficient updates): [11-calibration.md](./11-calibration.md)
- Webcam source: [09-data-sources.md](./09-data-sources.md) → "Webcam / visual verification"
- What the physics model can't see that CV can (real-time surface texture): [04-wind-effects.md](./04-wind-effects.md)

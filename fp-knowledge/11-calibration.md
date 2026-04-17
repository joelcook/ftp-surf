# 11 · Calibration Methodology

How to take the initial hand-tuned scoring model and progressively improve it against real observations. Without this loop, the coefficients are guesses. With it, the model can converge on actual Fort Pierce-specific accuracy over time.

## The core loop

1. **Before a session:** the model produces a predicted score for the session window. Record it.
2. **During/after the session:** the user (that's you) rates the actual conditions on the same 0–100 scale.
3. **Record both:** predicted score, actual score, all the input conditions, any relevant notes.
4. **Periodically:** analyze the accumulated log for systematic bias, adjust coefficients accordingly.

This is **supervised calibration** — using your own observations as ground truth. It's inherently subjective (your ratings are subject to mood, expectations, crowd, wave selection) but with enough samples the biases average out.

## What to log per session

Minimum:
- Date/time of session
- All forecast inputs (swell components, wind, tide, bar state)
- Predicted score from the model
- Actual rating (your 0–100 assessment of how the session was)
- Notes (free text)

Recommended additional fields:
- Which peak you surfed (First, Second, Third, OK Signs)
- Crowd level (empty / moderate / heavy / zoo)
- Tide stage during session (early rising, late falling, etc. — may differ from instantaneous)
- Swell trend during session (building, stable, dropping)
- Equipment used (longboard vs. shortboard — perception is different)
- Duration of session (longer sessions reveal more information)
- Session start/end times

## Rating consistency

Subjective ratings are the weakest link. Tips for consistency:

1. **Rate the wave, not the experience.** A session where you felt great but the waves were only 1-2 ft ankle-slappers should still rate low on wave quality.

2. **Use anchor points.** Calibrate your own rating scale with memorable sessions:
   - 90+: only the handful of session-of-the-year days you've had here
   - 70–90: clearly memorable good sessions
   - 50–70: fun, normal good days
   - 30–50: surfable but not great
   - <30: small, blown out, or both

3. **Don't let crowd factor into wave quality.** If the waves were great but the lineup was crowded, note the crowd separately — don't penalize the wave rating.

4. **Rate within 24 hr of the session.** Memory drift degrades ratings.

5. **Rate immediately after paddling in.** That's when impressions are freshest.

## Sample size needed

Rough guidelines for what you can learn at different log sizes:

| # of sessions | What you can learn |
|---|---|
| 5–10 | Gross direction of systematic bias (model consistently over/under-scoring) |
| 15–30 | Which factor is most out of calibration |
| 30–60 | First-order tuning of individual factor magnitudes |
| 60–100 | Directional breakdowns (e.g., NE swells vs. E swells bias differently) |
| 100–200 | Interaction effects (e.g., wind + tide combinations) |
| 200+ | Empirical coefficient fitting via regression |

**Realistic timeline:** if you surf 1–2 sessions per week and log them all, 60–100 sessions takes a year. This is a multi-year calibration project to get really right, but the first-order adjustments come much faster.

## Analysis techniques

### 1. Mean bias check
After you have 10+ sessions:
```
mean_bias = mean(predicted - actual)
```
If mean_bias > 5: model is over-scoring on average. Reduce multipliers across the board or reduce base_score magnitude.
If mean_bias < -5: model is under-scoring. Increase multipliers.

### 2. Bias by factor
Group sessions by which factor was "most active" and check bias separately:
- Sessions where jetty factor was > 1.15: is bias different from sessions where it was ~1.0?
- Sessions where wind factor < 0.7: is bias different from sessions with neutral wind?

If jetty-heavy sessions show positive bias (predicted > actual), the jetty factor is too generous.
If wind-penalty sessions show negative bias (predicted < actual), the wind penalty is too harsh.

### 3. Bias by direction
Plot predicted vs. actual on a 2D chart, colored by swell direction. Look for clusters of systematic error.

### 4. Bias by season / bar state
If post-bypass sessions consistently score higher than model predicts, the post-bypass bonus is too low. And vice versa.

### 5. Residual analysis
Compute `residual = actual - predicted`. Plot residuals against each input variable individually. If residuals correlate with an input, that input isn't being modeled correctly.

## First-order adjustments

Based on common patterns, here are the most likely calibration moves after the first 10–20 sessions:

### Move 1: Adjust the base score magnitude
If all sessions are systematically off by the same amount, the base_score log scaling is mis-calibrated. Adjust the multiplier (currently 20) up or down by 10–20% and re-evaluate.

### Move 2: Jetty sigma width
If sessions with near-090° swell direction consistently outperform predictions while off-axis sessions match predictions, the Gaussian is too narrow — increase σ from 30 to 40.
Opposite pattern: decrease σ.

### Move 3: Tide curve peak position
If you have sessions across a full tide range, plot actual rating vs. tide height. The peak of this curve may not be at 2.5–3.0 ft. Slide the piecewise function so its peak matches observed data.

### Move 4: Wind threshold
If sessions with 3–7 kt wind are consistently better than predicted (model is still applying some onshore penalty), the glass threshold should be higher (try 7 kt instead of 6).

### Move 5: Bar state magnitudes
After a dredging cycle, compare post-bypass sessions to pre-dredge sessions (holding swell/wind roughly constant). The observed quality difference may differ from the modeled 1.15 vs 0.85 (a 35% range). Adjust to match.

## Regression-based calibration (advanced)

Once you have ~50+ sessions, you can fit coefficients rather than hand-tune them.

### Setup
Each session is a data point: inputs X and an actual rating y. You want coefficients that make the model's predictions match y as closely as possible.

### Approach 1: Fit one factor at a time
Hold all but one factor at their current values; sweep the free factor's parameters (e.g., jetty σ) and find the value that minimizes mean-squared error. This preserves the interpretability of the model.

### Approach 2: Fit all factors simultaneously
Parameterize each factor with 2–4 free parameters (e.g., for jetty: baseline, amplitude, σ, center). Run a numerical optimizer (e.g., scipy.optimize.minimize) to find the joint optimum. More power but harder to interpret.

### Approach 3: Machine learning (advanced)
Train a small neural network or gradient-boosted model on (inputs → actual rating). Compare performance to the physical model. If ML wins meaningfully, investigate what it's capturing that the physical model misses.

### Warning: overfitting
With 50 sessions and 6+ factors with multiple parameters each, you can easily overfit the training data and produce a model that's worse on future sessions than the current hand-tuned one. Use train/test splits or cross-validation.

## Specific bias patterns to watch for

Based on the model's assumptions, look for these failure modes:

### "Small-day overestimation"
The model may give generous scores to 1–2 ft conditions with perfect wind/tide/direction. Empirically, small waves remain small — maybe 3/10 fun regardless of other factors. If you see this pattern, the base_score function may need a floor or a nonlinear compression for small waves.

### "Short-period closeout underestimation"
A 5 ft at 6 s windswell can look good on paper (energy is reasonable) but be mostly closeouts in reality. The period_discount function may need to go steeper for sub-7s swell, or a "peel angle" factor may be needed.

### "Crossing-swell inconsistency"
Days with two significantly different swell directions can surf better or worse than the energy-sum model suggests due to interference. If you see wide residuals on crossing-swell days, consider a crossing-swell penalty or interaction term.

### "Wind duration blindness"
If wind just started, the sea state is still transitioning; if it's been blowing 10 hours, the full wind sea has developed. Model that treats wind instantaneously may miss this. Log wind duration.

### "Forecast staleness"
If the input data is 3+ hours old, actual conditions may have drifted significantly. Flag stale inputs.

## What calibration cannot fix

- **Systematic bias in the inputs themselves.** If NDBC 41114 consistently reads low by 20% because of its offshore position, no calibration of factor coefficients will fix that — you need to transform the input.
- **Features not in the model.** If "day of week" matters (crowds), no calibration of wind/tide/etc. will capture it.
- **Non-stationary reality.** If the sandbar system fundamentally reorganizes (e.g., a major dredging project that relocates the jetty-side bars), the model calibrated on pre-project data won't apply.

## Reporting calibration health

A good forecast system exposes calibration metrics:
- Sample size of logged sessions
- Mean absolute error (MAE) between predicted and actual
- R² (fraction of variance in actual ratings explained by predictions)
- Bias by direction, by season, by bar state

These become a "forecast trust" indicator that a user can see alongside the raw score.

## Cross-references

- Model architecture and factors: [10-forecast-model.md](./10-forecast-model.md)
- Session logging structure (recommended): [12-local-knowledge.md](./12-local-knowledge.md) for context on what variables matter
- Advanced: ML-based rating from webcam video, active learning, three-way reconciliation: [13-ml-and-computer-vision.md](./13-ml-and-computer-vision.md)

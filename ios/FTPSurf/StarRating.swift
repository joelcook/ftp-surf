// StarRating maps the 0-100 score to 0-5 stars. Buckets match the web's
// starsOf() in internal/web/web.go — change one, change the other.

import SwiftUI

enum StarRating {
    static func stars(for score: Int) -> Int {
        switch score {
        case ..<15:  return 0
        case ..<30:  return 1
        case ..<50:  return 2
        case ..<65:  return 3
        case ..<80:  return 4
        default:     return 5
        }
    }
}

struct StarRow: View {
    let stars: Int
    var size: CGFloat = 18
    var active: Color = Palette.secondary
    var inactive: Color = Palette.outlineVariant.opacity(0.5)

    var body: some View {
        HStack(spacing: 1) {
            ForEach(0..<5, id: \.self) { i in
                Image(systemName: i < stars ? "star.fill" : "star")
                    .font(.system(size: size, weight: .semibold))
                    .foregroundStyle(i < stars ? active : inactive)
            }
        }
    }
}

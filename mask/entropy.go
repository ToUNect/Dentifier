package mask

import (
    "math"
    "regexp"
)

// detectEntropy はシャノン・エントロピーを用いて、高ランダムな文字列（シークレットの可能性が高いもの）を検出します。
func (m *Masker) detectEntropy(text string) []Match {
    // 16文字から64文字の、Base64や16進数などに使われる典型的なシークレット用英数字記号の塊をマッチします。
    re := regexp.MustCompile(`\b[a-zA-Z0-9+/=\-_]{16,64}\b`)
    indices := re.FindAllStringIndex(text, -1)
    var matches []Match

    for _, idx := range indices {
        start := idx[0]
        end := idx[1]
        val := text[start:end]

        // 数字のみの文字列は除外します（電話番号やマイナンバー、ID類は他で検知または除外すべきため）
        if isNumericOnly(val) {
            continue
        }

        // 一般的な単語の羅列とランダムなキーを区別するため、エントロピーを算出します。
        entropy := calculateEntropy(val)

        // エントロピー閾値（4.0以上）で高ランダム文字列を判定します。
        // （例: "thisisalongstring" => 3.12, "sk-proj-..." などのキー => 4.2以上）
        if entropy >= 4.0 {
            matches = append(matches, Match{
                Start: start,
                End:   end,
                Value: val,
                Type:  "SECRET",
            })
        }
    }
    return matches
}

// calculateEntropy はシャノン・エントロピーを計算します。
func calculateEntropy(s string) float64 {
    if len(s) == 0 {
        return 0
    }
    freq := make(map[rune]float64)
    for _, r := range s {
        freq[r]++
    }
    var entropy float64
    length := float64(len([]rune(s)))
    for _, count := range freq {
        p := count / length
        entropy -= p * math.Log2(p)
    }
    return entropy
}

// isNumericOnly は文字列が数字のみで構成されているかを判定します。
func isNumericOnly(s string) bool {
    for _, r := range s {
        if r < '0' || r > '9' {
            return false
        }
    }
    return true
}

package mask

import (
    "github.com/ikawaha/kagome-dict/ipa"
    "github.com/ikawaha/kagome/v2/tokenizer"
)

// detectKagome はKagome形態素解析器を使用して人名、組織名、地名を検出します。
func (m *Masker) detectKagome(text string) ([]Match, error) {
    if m.t == nil {
        t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
        if err != nil {
            return nil, err
        }
        m.t = t
    }

    tokens := m.t.Tokenize(text)
    var matches []Match

    for _, token := range tokens {
        if token.Class == tokenizer.DUMMY {
            continue
        }
        features := token.Features()
        if len(features) < 3 {
            continue
        }

        // IPA辞書の品詞体系における判定
        if features[0] == "名詞" && features[1] == "固有名詞" {
            var matchType string
            switch features[2] {
            case "人名":
                matchType = "NAME"
            case "組織":
				// 「組織」の他に「組織名」なども考慮する
                matchType = "ORGANIZATION"
            case "地域":
				// 「地域」の他に「地名」なども考慮する
                matchType = "LOCATION"
            }

            if matchType != "" {
                byteStart, byteEnd := runeToByteIndex(text, token.Start, token.End)
                matches = append(matches, Match{
                    Start: byteStart,
                    End:   byteEnd,
                    Value: text[byteStart:byteEnd],
                    Type:  matchType,
                })
            }
        }
    }

    return matches, nil
}

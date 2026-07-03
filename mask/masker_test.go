package mask

import (
    "strings"
    "testing"
)

// TestMask_Integration は各検出器が統合された全体的なマスキング処理をテストします。
func TestMask_Integration(t *testing.T) {
    masker := NewMasker()

    tests := []struct {
        name     string
        text     string
        cfg      Config
        validate func(t *testing.T, res *MaskResult)
    }{
        {
            name: "人名と組織名の一貫性置換テスト",
            text: "山田太郎さんは、ウェブクリエイティブ株式会社のエンジニアです。山田太郎さんは長瀞町に住んでいます。",
            cfg: Config{
                EnableKagome:     true,
                EnableHeuristics: true,
            },
            validate: func(t *testing.T, res *MaskResult) {
                t.Logf("MaskedText: %s", res.MaskedText)
                t.Logf("Replacements: %+v", res.Replacements)

                // 山田太郎さんが正しくダミー名に置換されているか
                if strings.Contains(res.MaskedText, "山田太郎") {
                    t.Errorf("MaskedText should not contain '山田太郎': %s", res.MaskedText)
                }
                // ウェブクリエイティブ株式会社が置換されているか
                if strings.Contains(res.MaskedText, "ウェブクリエイティブ") {
                    t.Errorf("MaskedText should not contain 'ウェブクリエイティブ': %s", res.MaskedText)
                }
                
                // 一貫性のテスト（同じ人名は同じダミー名に置換されているか）
                var firstDummy, secondDummy string
                for _, r := range res.Replacements {
                    if r.Original == "山田太郎" {
                        if firstDummy == "" {
                            firstDummy = r.Dummy
                        } else {
                            secondDummy = r.Dummy
                        }
                    }
                }
                if firstDummy == "" || secondDummy == "" {
                    t.Errorf("Expected two replacements for '山田太郎', got %v", res.Replacements)
                }
                if firstDummy != secondDummy {
                    t.Errorf("Consistency error: same original '山田太郎' replaced by different dummies '%s' and '%s'", firstDummy, secondDummy)
                }
            },
        },
        {
            name: "APIキーおよび正規表現テスト",
            text: "私のOpenAI APIキーは sk-proj-1234567890abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890abcdefgh です。連絡先は test@example.com です。",
            cfg: Config{
                EnableRegex: true,
            },
            validate: func(t *testing.T, res *MaskResult) {
                if strings.Contains(res.MaskedText, "sk-proj-") {
                    t.Errorf("MaskedText should mask API key: %s", res.MaskedText)
                }
                if strings.Contains(res.MaskedText, "test@example.com") {
                    t.Errorf("MaskedText should mask email: %s", res.MaskedText)
                }
                
                var foundKey, foundEmail bool
                for _, r := range res.Replacements {
                    if r.Type == "API_KEY" {
                        foundKey = true
                    }
                    if r.Type == "EMAIL" {
                        foundEmail = true
                    }
                }
                if !foundKey {
                    t.Error("Expected to find API_KEY replacement")
                }
                if !foundEmail {
                    t.Error("Expected to find EMAIL replacement")
                }
            },
        },
        {
            name: "エントロピー解析による未知のシークレット検出テスト",
            text: "AWS_SECRET_KEY = \"aB1fG9+xKz/2wQpL7mN9eR4tY2uI0oP8\"",
            cfg: Config{
                EnableRegex:   true,
                EnableEntropy: true,
            },
            validate: func(t *testing.T, res *MaskResult) {
                // エントロピーでシークレット値がマスクされているか
                if strings.Contains(res.MaskedText, "aB1fG9+xKz/2wQpL") {
                    t.Errorf("MaskedText should mask random secret: %s", res.MaskedText)
                }
                
                var foundSecret bool
                for _, r := range res.Replacements {
                    if r.Type == "SECRET" {
                        foundSecret = true
                    }
                }
                if !foundSecret {
                    t.Error("Expected to find SECRET replacement via entropy")
                }
            },
        },
        {
            name: "競合解決のテスト (最長マッチの優先)",
            text: "株式会社ウェブクリエイティブ",
            cfg: Config{
                EnableKagome:     true,
                EnableHeuristics: true,
            },
            validate: func(t *testing.T, res *MaskResult) {
                // Kagomeの「ウェブクリエイティブ」とHeuristicsの「株式会社ウェブクリエイティブ」が競合した場合、
                // 最長である「株式会社ウェブクリエイティブ」全体が1つのダミー（例：ダミー株式会社）に置換されるべき。
                // 置換結果が2つのダミーに分かれていないか確認する
                if len(res.Replacements) != 1 {
                    t.Errorf("Expected exactly 1 replacement, got %d: %v", len(res.Replacements), res.Replacements)
                }
                if res.Replacements[0].Original != "株式会社ウェブクリエイティブ" {
                    t.Errorf("Expected original to be '株式会社ウェブクリエイティブ', got '%s'", res.Replacements[0].Original)
                }
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            masker.Reset()
            res, err := masker.Mask(tt.text, tt.cfg)
            if err != nil {
                t.Fatalf("Mask error: %v", err)
            }
            tt.validate(t, res)
        })
    }
}

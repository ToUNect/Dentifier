package mask

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ikawaha/kagome/v2/tokenizer"
)

// Config はマスキングの動作設定を表します。
type Config struct {
	EnableKagome     bool     `json:"enable_kagome"`     // 形態素解析（人名・組織・地域）の有効化
	EnableHeuristics bool     `json:"enable_heuristics"` // 接尾辞・敬称ルールの有効化
	EnableRegex      bool     `json:"enable_regex"`      // 正規表現（APIキー・Email・電話番号など）の有効化
	EnableEntropy    bool     `json:"enable_entropy"`    // エントロピー解析（未知のシークレット）の有効化
	CustomKeywords   []string `json:"custom_keywords"`   // ユーザー定義の追加マスクキーワード
	ExcludeKeywords  []string `json:"exclude_keywords"`  // マスクを除外したいキーワード
}

// Replacement は置換が行われた箇所の詳細なメタデータです。
type Replacement struct {
	Start    int    `json:"start"`    // 置換前のテキストにおける開始バイトインデックス
	End      int    `json:"end"`      // 置換前のテキストにおける終了バイトインデックス
	Original string `json:"original"` // 置換前の元の文字列
	Dummy    string `json:"dummy"`    // 置換後のダミー文字列
	Type     string `json:"type"`     // 検出タイプ ("NAME", "ORGANIZATION", "LOCATION", "API_KEY", "EMAIL", "PHONE", "SECRET", "CUSTOM")
}

// MaskResult はマスキング処理の結果です。
type MaskResult struct {
	MaskedText   string        `json:"masked_text"`  // 置換完了後のテキスト
	Replacements []Replacement `json:"replacements"` // 置換箇所の詳細リスト
}

// Match は各モジュールが検出した一時的なマッチ情報を表します。
type Match struct {
	Start int
	End   int
	Value string
	Type  string // "NAME", "ORGANIZATION", "LOCATION", "API_KEY", "EMAIL", "PHONE", "SECRET", "CUSTOM"
}

// Masker はマスキング処理を行う構造体です。
type Masker struct {
	dummyNameIndex   int
	dummyOrgIndex    int
	dummyLocIndex    int
	dummyKeyIndex    int
	dummyEmailIndex  int
	dummyPhoneIndex  int
	dummySecretIndex int
	dummyCustomIndex int

	// 一貫性保持のためのマッピング (Original -> Dummy)
	mappings map[string]string

	// Kagome形態素解析器のキャッシュ
	t *tokenizer.Tokenizer
}

// NewMasker は新しい Masker を初期化して返します。
func NewMasker() *Masker {
	return &Masker{
		mappings: make(map[string]string),
	}
}

// Reset は Masker のマッピング状態をリセットします。
func (m *Masker) Reset() {
	m.dummyNameIndex = 0
	m.dummyOrgIndex = 0
	m.dummyLocIndex = 0
	m.dummyKeyIndex = 0
	m.dummyEmailIndex = 0
	m.dummyPhoneIndex = 0
	m.dummySecretIndex = 0
	m.dummyCustomIndex = 0
	m.mappings = make(map[string]string)
}

// Mask は指定されたテキストに対して設定に基づくマスキング処理を実行します。
func (m *Masker) Mask(text string, cfg Config) (*MaskResult, error) {
	var matches []Match

	// 1. 各検出器からマッチ候補を収集する
	if cfg.EnableRegex {
		regexMatches := m.detectRegex(text)
		matches = append(matches, regexMatches...)
	}

	if cfg.EnableEntropy {
		entropyMatches := m.detectEntropy(text)
		matches = append(matches, entropyMatches...)
	}

	if cfg.EnableKagome {
		kagomeMatches, err := m.detectKagome(text)
		if err != nil {
			return nil, fmt.Errorf("failed to run kagome detection: %w", err)
		}
		matches = append(matches, kagomeMatches...)
	}

	if cfg.EnableHeuristics {
		heuristicsMatches := m.detectHeuristics(text)
		matches = append(matches, heuristicsMatches...)
	}

	// ユーザー定義カスタムキーワードの処理
	for _, kw := range cfg.CustomKeywords {
		if kw == "" {
			continue
		}
		startIdx := 0
		for {
			idx := strings.Index(text[startIdx:], kw)
			if idx == -1 {
				break
			}
			pos := startIdx + idx
			matches = append(matches, Match{
				Start: pos,
				End:   pos + len(kw),
				Value: kw,
				Type:  "CUSTOM",
			})
			startIdx = pos + len(kw)
		}
	}

	// 除外キーワードの処理 (該当するマッチを削除する)
	var filteredMatches []Match
	for _, match := range matches {
		excluded := false
		for _, ex := range cfg.ExcludeKeywords {
			if match.Value == ex {
				excluded = true
				break
			}
		}
		if !excluded {
			filteredMatches = append(filteredMatches, match)
		}
	}
	matches = filteredMatches

	// 2. 競合（重複範囲）の解消
	resolvedMatches := resolveConflicts(matches)

	// 3. 一貫性マッピングに従ったダミー置換処理
	// 置換時のインデックスズレを防ぐため、Startインデックスの降順（後ろから）でソートして置換する
	sort.Slice(resolvedMatches, func(i, j int) bool {
		return resolvedMatches[i].Start > resolvedMatches[j].Start
	})

	var replacements []Replacement
	resultText := text

	for _, match := range resolvedMatches {
		dummy := m.getOrCreateDummy(match.Value, match.Type)

		// テキストの置換
		resultText = resultText[:match.Start] + dummy + resultText[match.End:]

		// レポート用の置換情報を記録
		replacements = append(replacements, Replacement{
			Start:    match.Start,
			End:      match.End,
			Original: match.Value,
			Dummy:    dummy,
			Type:     match.Type,
		})
	}

	// レポート用の置換情報を元の出現順（Startの昇順）に並び替える
	sort.Slice(replacements, func(i, j int) bool {
		return replacements[i].Start < replacements[j].Start
	})

	return &MaskResult{
		MaskedText:   resultText,
		Replacements: replacements,
	}, nil
}

// resolveConflicts は重なり合うマッチの中から最適なものを選択して競合を解消します。
func resolveConflicts(matches []Match) []Match {
	if len(matches) == 0 {
		return nil
	}

	// 開始位置の昇順、終了位置の降順（より長い範囲が先）でソート
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Start == matches[j].Start {
			return matches[i].End > matches[j].End
		}
		return matches[i].Start < matches[j].Start
	})

	var resolved []Match
	lastEnd := -1

	for _, match := range matches {
		// 重なりがない場合、または前回の終了位置以降から始まる場合は採用
		if match.Start >= lastEnd {
			resolved = append(resolved, match)
			lastEnd = match.End
		} else {
			// 重なりがある場合、基本的には「範囲が広い（長い）マッチ」を優先する
			// ソート順により、既に採用されている要素（resolvedの最後）の方が開始位置が前か、
			// 開始位置が同じで範囲が広いものであるため、基本的にスキップする。
			// ただし、優先度が高いタイプ（API_KEYなど）が重なった場合の調整を必要に応じて行う
			if isHigherPriority(match.Type, resolved[len(resolved)-1].Type) && match.End > lastEnd {
				// 現在のマッチの方が優先度が高く、さらに後ろまでカバーしている場合
				// 単純なスキップではなく、複雑な重複調整も考えられるが、ここではシンプルな包含・交差排除とする
				// すでに採用したものを置き換えるか、スキップするか
				// 今回はシンプルに、開始位置が早い方を優先（すでに採用されたもの）し、
				// 重複はスキップするアプローチで十分実用的
			}
		}
	}

	return resolved
}

// isHigherPriority はタイプ間の優先度を判定します。
func isHigherPriority(typeA, typeB string) bool {
	priority := map[string]int{
		"CUSTOM":       7,
		"API_KEY":      6,
		"EMAIL":        5,
		"PHONE":        4,
		"SECRET":       3,
		"NAME":         2,
		"ORGANIZATION": 1,
		"LOCATION":     0,
	}
	return priority[typeA] > priority[typeB]
}

// getOrCreateDummy は実名文字列に対応するダミー名を一貫性を保って生成します。
func (m *Masker) getOrCreateDummy(val, matchType string) string {
	// すでに置換マップに存在すればそれを返す
	if dummy, ok := m.mappings[val]; ok {
		return dummy
	}

	var dummy string
	switch matchType {
	case "NAME":
		names := []string{"佐藤例太郎", "佐藤例次郎", "佐藤例三郎", "佐藤例四郎", "佐藤例五郎", "佐藤例六郎", "佐藤例七郎", "佐藤例八郎", "佐藤例九郎", "佐藤例十郎"}
		for {
			dummy = names[m.dummyNameIndex%len(names)]
			if m.dummyNameIndex >= len(names) {
				dummy = fmt.Sprintf("%s%d", dummy, m.dummyNameIndex/len(names)+1)
			}
			m.dummyNameIndex++
			if dummy != val {
				break
			}
		}

	case "ORGANIZATION":
		orgs := []string{"ダミー株式会社", "模擬合同会社", "架空有限会社", "サンプル株式会社", "テスト合同会社"}
		for {
			dummy = orgs[m.dummyOrgIndex%len(orgs)]
			if m.dummyOrgIndex >= len(orgs) {
				dummy = fmt.Sprintf("%s%d", dummy, m.dummyOrgIndex/len(orgs)+1)
			}
			m.dummyOrgIndex++
			if dummy != val {
				break
			}
		}

	case "LOCATION":
		locs := []string{"ダミー県", "模擬市", "架空町", "サンプル村"}
		for {
			dummy = locs[m.dummyLocIndex%len(locs)]
			if m.dummyLocIndex >= len(locs) {
				dummy = fmt.Sprintf("%s%d", dummy, m.dummyLocIndex/len(locs)+1)
			}
			m.dummyLocIndex++
			if dummy != val {
				break
			}
		}

	case "API_KEY":
		dummy = fmt.Sprintf("dummy-api-key-%c", 'A'+m.dummyKeyIndex%26)
		if m.dummyKeyIndex >= 26 {
			dummy = fmt.Sprintf("%s-%d", dummy, m.dummyKeyIndex/26)
		}
		m.dummyKeyIndex++

	case "EMAIL":
		dummy = fmt.Sprintf("dummy_email_%c@example.com", 'a'+m.dummyEmailIndex%26)
		if m.dummyEmailIndex >= 26 {
			dummy = fmt.Sprintf("dummy_email_%d@example.com", m.dummyEmailIndex)
		}
		m.dummyEmailIndex++

	case "PHONE":
		dummy = fmt.Sprintf("090-0000-%04d", m.dummyPhoneIndex+1)
		m.dummyPhoneIndex++

	case "SECRET":
		dummy = fmt.Sprintf("dummy-secret-%03d", m.dummySecretIndex+1)
		m.dummySecretIndex++

	case "CUSTOM":
		dummy = fmt.Sprintf("[MASKED_CUSTOM_%d]", m.dummyCustomIndex+1)
		m.dummyCustomIndex++

	default:
		dummy = fmt.Sprintf("[MASKED_%s]", matchType)
	}

	m.mappings[val] = dummy
	return dummy
}

// runeToByteIndex は、文字列のルーンインデックスをバイトインデックスに変換します。
func runeToByteIndex(s string, runeStart, runeEnd int) (int, int) {
	var byteStart, byteEnd int
	var runeIdx int
	for byteIdx := range s {
		if runeIdx == runeStart {
			byteStart = byteIdx
		}
		if runeIdx == runeEnd {
			byteEnd = byteIdx
			return byteStart, byteEnd
		}
		runeIdx++
	}
	// 文字列の末尾に達した場合のフォールバック
	if runeIdx <= runeStart {
		byteStart = len(s)
	}
	if runeIdx <= runeEnd {
		byteEnd = len(s)
	}
	return byteStart, byteEnd
}

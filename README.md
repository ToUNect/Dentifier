# Dentifier

入力テキストから、個人情報（PII: Personally Identifiable Information）や機密情報（APIキー、Email、電話番号、組織名、地名など）を自動検出し、安全なダミーデータに置換するGo製のローカル専用アプリケーションです。

---

## 主な機能

1. **完全ローカル処理**
   - 外部APIへの通信を行わず、形態素解析の辞書もバイナリに内包しているため、機密情報を一切外部に送信することなく安全に処理できます。
2. **多様なUIへの統合（疎結合設計）**
   - 単体で動作するCLIとしての利用のほか、出力をメタデータ付きJSONにすることで、Raycast拡張機能やGUIアプリのバックエンドとしてシームレスに組み込めます。
   - オプションでローカルREST APIサーバーとしても起動可能です。
3. **ハイブリッド検出エンジン**
   - **日本語形態素解析 (Kagome v2)**: 人名・組織名・地名を辞書ベースで検出。
   - **敬称・接尾辞補正 (ヒューリスティクス)**: 「〇〇さん」「株式会社〇〇」等の前後関係から、辞書にない未知の固有名詞を補正検出。
   - **正規表現ルール**: 主要サービス（AWS, GCP, GitHub, OpenAI, Slack等）のAPIキー、Email、電話番号、IPアドレスを検出。
   - **シャノン・エントロピー解析**: 特定の長さ以上でランダム性の高い文字列を「未知のシークレットキー」として自動検出。
4. **一貫性のあるダミー置換**
   - テキスト中に同じ元の値（例: 「山田太郎」）が複数回現れた場合、毎回同じダミーデータ（例:「佐藤例太郎」「佐藤例次郎」）に一貫して置換されるため、文章の文脈や関係性を崩しません。

---

## 導入方法

Go環境（1.20以上推奨）がインストールされている必要があります。

```bash
# リポジトリの初期化とビルド
go build -o Dentifier.exe main.go
```

---

## 使い方

### 1. CLIモード

標準入力または引数からテキストを受け取り、ダミー化されたテキストを返します。

```bash
# 標準入力からパイプで流し込む
echo "山田太郎さんは、ToUNectのエンジニアです。" | ./Dentifier.exe

# 引数として直接渡す
./Dentifier.exe "連絡先は test@example.com です。"
```

#### JSONメタデータ出力 (`-json`)
Raycast連携などで「どの文字が、どの位置で、何のタイプとしてマスクされたか」の位置データ（メタデータ）が必要な場合は、`-json` フラグを付与します。

```bash
echo "山田太郎さん" | ./Dentifier.exe -json
```
**レスポンス例**:
```json
{
    "masked_text": "佐藤例太郎さん",
    "replacements": [
        {
            "start": 0,
            "end": 12,
            "original": "山田太郎",
            "dummy": "佐藤例太郎",
            "type": "NAME"
        }
    ]
}
```

#### 検出器のON/OFFフラグ
不要な検出器を無効化できます。
- `-kagome=false` : 形態素解析を無効化
- `-heuristics=false` : 敬称・接尾辞補正を無効化
- `-regex=false` : 正規表現検出を無効化
- `-entropy=false` : エントロピー解析を無効化

---

### 2. ローカルREST APIサーバーモード (`-server`)

`-server` フラグを指定すると、ローカルで軽量なWebサーバーが起動します。

```bash
./Dentifier.exe -server -port 8080
```

#### エンドポイント: `POST /mask`
CORSに対応しており、WebブラウザやRaycast拡張のJavaScriptから直接APIを叩くことができます。

**リクエスト例**:
```json
{
  "text": "私のAPIキーは sk-proj-1234567890abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890abcdefgh です。",
  "config": {
    "enable_kagome": true,
    "enable_heuristics": true,
    "enable_regex": true,
    "enable_entropy": true,
    "custom_keywords": [],
    "exclude_keywords": []
  }
}
```

**RESレスポンス例**:
```json
{
  "masked_text": "私のAPIキーは dummy-api-key-A です。",
  "replacements": [
    {
      "start": 18,
      "end": 98,
      "original": "sk-proj-1234567890abcdefghijklmnopqrstuvwxyz...",
      "dummy": "dummy-api-key-A",
      "type": "API_KEY"
    }
  ]
}
```

---

## 開発ライセンス

本プロジェクトはMITライセンスのもとで公開されています。
形態素解析エンジンとして [Kagome (v2)](https://github.com/ikawaha/kagome) (MIT License) およびその辞書データを使用しています。

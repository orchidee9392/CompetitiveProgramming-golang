# CompetitiveProgramming-golang

Go 言語で競技プログラミングを進めるためのテンプレートやユーティリティの集まりです。

## ディレクトリ構成

### contests

各種コンテストの回答を保管します。代表的な配置は次のとおりです。
- AtCoder ABC: `contests/atcoder/abc300/a.go` のようにコンテスト配下に問題コード (`a`, `b` など) の Go ファイルを直接生成します。
- Paiza: `contests/paiza/C166/main.go` のように問題コードごとのディレクトリを掘り、テンプレートを展開します。

メモや補助資料も同じディレクトリに置いて構いません。Paiza についてはサービス規約でコード公開が禁止されているため、リポジトリでは共有しないように注意してください。

### lib

使い回したい関数やデータ構造などをカテゴリー別にまとめます（例: `lib/graph/main.go`）。ここに置いたコードは VS Code のスニペットに変換できるよう、次のメタコメントを必ず付けてください。

```go
// @ title: [スニペットのタイトル]
// @ prefix: [VSCode で利用するプレフィックス]
// @ desc: [簡潔な説明]

package main

import (
    "fmt"
)

// @ snippet_start

func sample() {

}

// @ snippet_end
```

`// @ snippet_start` と `// @ snippet_end` を指定した場合は、その範囲のみがスニペットになります。指定しない場合は `package` と `import` を取り除いた本体がスニペットとして出力されます。

### tools

開発を補助するコマンドラインツールをまとめています。

- `tools/lib_2_snippet.go` — `lib` 配下の Go ファイルから VS Code スニペットを生成します。
- `tools/atcoder` — AtCoder ABC 用の問題ファイル (`a.go` など) を生成するスキャフォルダーです。
- `tools/paiza` — Paiza の練習問題（例: `C166`）用ディレクトリを生成します。

## Make タスク

いくつかの共通作業は Makefile から実行できます。

- `make snippets` — `lib` の内容から `.vscode/lib.code-snippets` を更新します。
- `make abc300` — `tools/atcoder` を使って `contests/atcoder/abc300` に `a.go`, `b.go` ... を生成します（`PROBLEMS` 変数で出力対象を調整できます）。
- `make paiza` — `PAIZA_PROBLEMS` 変数で指定したコード（デフォルト `A100`）を生成します。
- `make paizaA100` のようにターゲット末尾に問題コードを付けると、その値がそのまま生成対象になります。複数指定したい場合は `make paizaA100,B200` のようにカンマ区切りで呼び出してください。

必要に応じて各ツールに `-template` や `-out` オプションを指定することで、テンプレートファイルや出力先を変更できます。

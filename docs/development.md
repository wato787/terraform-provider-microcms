# 開発とテスト

Go 1.25 以上と Terraform CLI を用意し、リポジトリのルートで実行します。ビルドと通常のテストには microCMS の認証情報は不要です。

## 自動テスト

```sh
go test -race ./...
go vet -tags live ./...
terraform fmt -check -recursive examples
```

`go vet -tags live` は実サービス向けのテストコードも静的に検査します。テスト自体は実行しません。[CI](../.github/workflows/ci.yml) では [配布物の検証](releasing.md) も行います。

## ソースからビルドする

macOS / Linux でソースからビルドし、一時ミラーを使って設定例を検証します。`0.0.1` はローカル検証用の仮バージョンです。

```sh
tmp=$(mktemp -d)
target="$(go env GOOS)_$(go env GOARCH)"
dest="$tmp/mirror/registry.terraform.io/wato787/microcms/0.0.1/$target"
mkdir -p "$dest"
go build -o "$dest/terraform-provider-microcms_v0.0.1" .
cp examples/provider/main.tf examples/resources/microcms_api/resource.tf "$tmp/"
terraform -chdir="$tmp" init -backend=false -plugin-dir="$tmp/mirror"
terraform -chdir="$tmp" validate
terraform -chdir="$tmp" providers schema -json
```

既存 API を読み取る場合は上の `cp` を `cp examples/data-sources/*.tf "$tmp/"` に変更し、[環境変数](index.md) を設定してから `terraform -chdir="$tmp" plan -var='endpoint=articles'` を実行します。`articles` は実際の endpoint に置き換えてください。継続して管理する場合は State を一時ディレクトリに置かず、永続的な作業先を使ってください。

## 接続確認（読み取り専用）

マネジメント API の「API情報の取得」権限を有効にします。リポジトリ直下に Git 管理外の `.env` を作成し、次の値を引用符なしで指定します。

```dotenv
MICROCMS_SERVICE_ID=your-service-id
MICROCMS_API_KEY=
```

キーを入力して保存し、`./scripts/check-connection.sh` を実行します。API 一覧を取得し、1件以上あれば先頭のスキーマも取得します。API の作成・変更は行いません。空でない環境変数が優先されます。`.env` を読むのはこのスクリプトのみです。Terraform から使う場合は環境変数を設定してください。

## API の作成・更新テスト

**実行ごとに API を1件作成します。** 「API情報の取得」「APIの作成」「APIの更新」の権限を持つ検証専用サービスを使ってください。`MICROCMS_SERVICE_ID` と `MICROCMS_API_KEY` は環境変数で設定します。

```sh
MICROCMS_CREATE_TEST_API=1 go test -tags live -count=1 -v -run '^TestLive$' ./internal/phase0
```

このテストはマネジメント API を直接呼び出します。`tfprobe-` で始まる新規 API にテキストフィールドを作成し、`summary` を追加します。作成・更新のたびに一覧と詳細を読み直して送信した定義と比較します。

途中で失敗した場合も、ログに表示されたエンドポイントを管理画面で確認してください。作成された検証用 API は手動で削除します。

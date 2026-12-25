# terraform-provider-microcms

microCMS の API 定義を Terraform で管理するための非公式・個人開発プロジェクトです。microCMS 公式とは関係ありません。公式版が登場した際はそちらを案内し、開発を終了する予定です。

Phase 2 まで実装済みです。Provider はマネジメント API クライアントを初期化します。Terraform のリソースとデータソースはまだありません。Terraform Registry 未公開です。

## 設定

[設定例](examples/provider/main.tf) では環境変数から値を読み込みます。

| HCL | 環境変数 | 内容 |
| --- | --- | --- |
| `service_id` | `MICROCMS_SERVICE_ID` | ドメインを含まないサービス ID |
| `api_key` | `MICROCMS_API_KEY` | マネジメント API キー。環境変数を推奨 |

HCL の指定を優先し、省略時に環境変数を使います。キーをリポジトリに保存しないでください。現段階では Terraform がリソースを処理しないため、設定値の解決は Go テストで検証します。`terraform validate` では接続やキーの有効性は確認できません。

## 接続確認（読み取り専用）

マネジメント API の「API情報の取得」権限を有効にします。リポジトリ直下に Git 管理外の `.env` を作成し、次の値を引用符なしで指定します。

```dotenv
MICROCMS_SERVICE_ID=your-service-id
MICROCMS_API_KEY=
```

キーを入力して保存し、`./scripts/check-connection.sh` を実行します。API 一覧を取得し、1件以上あれば先頭のスキーマも取得します。API の作成・変更は行いません。空でない環境変数が優先されます。`.env` を読むのはこのスクリプトのみです。Terraform から使う場合は環境変数を設定してください。

[マネジメント API](https://document.microcms.io/management-api/introduction) の一覧・詳細取得、作成、更新を Go クライアントで扱います。作成と更新はモックでテストします。PUT は定義全体を置換するため、通信失敗時に自動再試行しません。

## 開発

Go 1.25 以上で、認証情報なしで実行できます。

```sh
go test ./...
go vet -tags live ./...
```

ローカルで起動を確認するには、リポジトリ直下で以下を実行します。0.0.1 はローカル検証用の仮バージョンです。

```sh
tmp=$(mktemp -d)
target="$(go env GOOS)_$(go env GOARCH)"
dest="$tmp/mirror/registry.terraform.io/wato787/microcms/0.0.1/$target"
mkdir -p "$dest"
go build -o "$dest/terraform-provider-microcms_v0.0.1" .
cp examples/provider/main.tf "$tmp/"
terraform -chdir="$tmp" init -backend=false -plugin-dir="$tmp/mirror"
terraform -chdir="$tmp" validate
terraform -chdir="$tmp" providers schema -json
```

[Phase 0 のスキーマ変換テストと実サービスでの検証手順](docs/phase-0.md)

## v0.1 の予定

1. Provider の初期化と認証
2. マネジメント API クライアント
3. `microcms_api` の作成、読み取り、更新、Import
4. 参照、カスタムフィールドなどへの対応
5. 意図しない上書きの防止と Terraform の差分検証
6. 単体・一覧のデータソース
7. ドキュメントとリリース準備

[MIT License](LICENSE)

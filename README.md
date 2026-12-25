# terraform-provider-microcms

microCMS の API 定義を Terraform で管理するための非公式・個人開発プロジェクトです。microCMS 公式とは関係ありません。公式版が登場した際はそちらを案内し、開発を終了する予定です。

Phase 6 では [microcms_api](examples/resources/microcms_api/resource.tf) で全15種のフィールドを定義し、API を作成・取得・更新・Import できます。[データソース](examples/data-sources/read.tf) で既存 API の一覧・詳細も読み取れます。Terraform Registry 未公開です。

## 設定

[設定例](examples/provider/main.tf) では環境変数から値を読み込みます。

| HCL | 環境変数 | 内容 |
| --- | --- | --- |
| `service_id` | `MICROCMS_SERVICE_ID` | ドメインを含まないサービス ID |
| `api_key` | `MICROCMS_API_KEY` | マネジメント API キー。環境変数を推奨 |

HCL の指定を優先し、省略時に環境変数を使います。キーをリポジトリに保存しないでください。`terraform validate` では接続やキーの有効性は確認できません。

## 接続確認（読み取り専用）

マネジメント API の「API情報の取得」権限を有効にします。リポジトリ直下に Git 管理外の `.env` を作成し、次の値を引用符なしで指定します。

```dotenv
MICROCMS_SERVICE_ID=your-service-id
MICROCMS_API_KEY=
```

キーを入力して保存し、`./scripts/check-connection.sh` を実行します。API 一覧を取得し、1件以上あれば先頭のスキーマも取得します。API の作成・変更は行いません。空でない環境変数が優先されます。`.env` を読むのはこのスクリプトのみです。Terraform から使う場合は環境変数を設定してください。

[マネジメント API](https://document.microcms.io/management-api/introduction) の一覧・詳細取得、作成、更新を Go クライアントで扱います。GET が HTTP 429 を返した場合のみ最大2回再試行します。Retry-After が10秒を超えるときは待たずにエラーを返します。POST と PUT は自動再送しません。

## 既存 API の読み取り（Data Sources）

「API情報の取得」権限で利用できます。既存 API を管理対象に加える必要はありません。取得した定義は Terraform の State に保存されます。

```hcl
data "microcms_apis" "all" {}

data "microcms_api" "articles" {
  endpoint = "articles"
}

output "endpoints" {
  value = [for api in data.microcms_apis.all.apis : api.endpoint]
}

output "article_fields" {
  value = [for field in data.microcms_api.articles.fields : field.id]
}
```

- `microcms_apis` は引数不要です。`apis` に `endpoint`、`name`、`type` をエンドポイント昇順で返します。0件の場合は空リストです。各 API の詳細は取得しません。
- `microcms_api` は `endpoint` が必須です。一覧と詳細を照合して `name`、`type`、`fields`、`custom_fields` を返します。一覧に対象がなければエラーになります。
- `fields` は表示順を維持し、下記の Resource と同じ属性を持ちます。`options_json` は既定値を正規化した JSON 文字列です。設定がなければ null になります。`custom_fields` の各要素は `id`、`name`、`columns`、`fields` を持ちます。カスタム定義がなければ空リストです。

[実行例](examples/data-sources) は `terraform plan -var='endpoint=articles'` のように既存のエンドポイントを指定します。Registry 未公開のため、下記のローカル起動手順でコピー元を `examples/data-sources/*.tf` に変更して利用してください。

## microcms_api（Resource）

[Provider 設定](examples/provider/main.tf) と [Resource の例](examples/resources/microcms_api/resource.tf) を同じディレクトリに置きます。API 情報の取得に加え、作成・更新にはそれぞれ対応する権限が必要です。

- `name`、`endpoint`、`type`（`list` または `object`）を指定します。作成後に type は変更できません。
- 1個以上の `field` を表示順に定義します。`id`、`name`、`kind` が必須です。`required` と `is_unique` の既定値は false です。`description` を指定できます。`is_unique` はトップレベルの text 専用です。
- [更新](https://document.microcms.io/management-api/put-apis) は下書きを含む保存済みコンテンツが0件のときに限ります。省略したフィールドは削除されます。未対応の設定や plan 後の変更を検出すると更新を中止します。最終確認と PUT の間は同時編集を避けてください。
- API の削除は未対応です。`terraform destroy` はエラーになります。API を残して管理だけ終了する場合は構成から該当ブロックを外し、`terraform state rm microcms_api.notes` で State から外します。

### フィールド設定

[記事とカテゴリーの構成例](examples/fields/articles.tf) では API 間の依存関係と2列のカスタムフィールドを定義しています。新規作成には API 枠を2件使います。拡張フィールドの URL は利用するサービスに合わせて変更してください。

| kind | 設定方法 |
| --- | --- |
| text / textArea | 文字列の初期値は `initial_value`。文字数や正規表現は `options_json` |
| richEditorV2 | ツールバー、色、文字サイズ、カスタム class |
| media / mediaList / file | 画像サイズ、複数画像の配置。file は対応プランのみ |
| date / number / boolean | 日付表示、数値範囲、型に応じた初期値 |
| select | `multipleSelect` と `selectItems`。各選択肢には差分を安定させるため英数字・ハイフン・アンダースコアからなる10文字の固定 ID を指定 |
| relation / relationList | `reference = microcms_api.categories.endpoint`。自己参照は API 作成後に追加 |
| iframe | `iframeUrl` に拡張フィールドの URL |
| custom / repeater | `custom_field` ブロックの ID を `customFieldId` または `customFieldIds` で参照。列配置は `columns` に全メンバーを1回ずつ指定 |

種別固有の設定は [公式の POST 仕様](https://document.microcms.io/management-api/post-apis) のプロパティ名で `options_json = jsonencode({ ... })` に渡します。文字列の初期値（text、textArea、media、file、date）は `initial_value`、数値・真偽値・配列は `options_json` 内の `initialValue` を使います。未指定の既定値は Import 時に省略します。明示的に既定値を指定すると、Import 直後に差分が出る場合があります。JSON の書式や既定値の表現だけが異なる場合は、apply で State のみ更新し、PUT を省略します。

### 更新時の安全対策

- 作成・Import 時にサービス ID をリソースの非公開 State に記録します。API キーは記録しません。別サービスの同名 API への切り替えは拒否します。旧バージョンの State には識別情報がないため、最初に元のサービスを指定して `terraform apply -refresh-only` で記録してください。
- フィールドの削除や kind 変更は対象 ID を plan で警告します。カスタム定義とその配下も対象です。警告は削除を禁止しないため、意図した変更か確認してください。API 自体の削除と list / object の切り替えは plan 段階で止めます。
- apply 直前に一覧と詳細を再取得します。plan 後に変更された場合は古い plan を破棄し、管理画面と構成を確認して再度 plan してください。最終 GET から PUT までの変更は検出できません。
- 詳細レスポンスの定義が不完全な場合や未対応の設定を検出した場合は処理を停止します。一覧に対象がなく、かつ詳細 GET が 404 の場合に限り、削除済みと判断します。

既存 API は対応する構成を記述してから endpoint を指定して取り込みます。意図しない変更がないか plan を確認してください。

```sh
terraform import microcms_api.notes notes
terraform plan
```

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
cp examples/provider/main.tf examples/resources/microcms_api/resource.tf "$tmp/"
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

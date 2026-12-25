---
page_title: "microcms_api Resource"
description: "microCMS の API 定義とフィールドの作成・更新・Import。"
---

# microcms_api Resource

[Provider 設定](../../examples/provider/main.tf) と [Resource の例](../../examples/resources/microcms_api/resource.tf) を同じディレクトリに置きます。API 情報の取得に加え、作成・更新にはそれぞれ対応する権限が必要です。

```hcl
resource "microcms_api" "notes" {
  name     = "Notes"
  endpoint = "notes"
  type     = "list"

  field {
    id       = "title"
    name     = "Title"
    kind     = "text"
    required = true
  }
}
```

## 引数

- `name`、`endpoint`、`type`（`list` または `object`）を指定します。作成後に type は変更できません。
- 1個以上の `field` を表示順に定義します。`id`、`name`、`kind` が必須です。`required` と `is_unique` の既定値は false です。`description` を指定できます。`is_unique` はトップレベルの text 専用です。
- [更新](https://document.microcms.io/management-api/put-apis) は下書きを含む保存済みコンテンツが0件のときに限ります。省略したフィールドは削除されます。未対応の設定や plan 後の変更を検出すると更新を中止します。最終確認と PUT の間は同時編集を避けてください。
- API の削除は未対応です。`terraform destroy` はエラーになります。API を残して管理だけ終了する場合は構成から該当ブロックを外し、`terraform state rm microcms_api.notes` で State から外します。

endpoint は3〜32文字の半角英小文字・数字・ハイフン・アンダースコアで指定します。変更すると、既存 API の旧 endpoint に対して更新を行います。呼び出し元の URL も変更が必要です。field の ID は2〜20文字の半角英数字・ハイフン・アンダースコアで、同じリスト内で一意にしてください。

## フィールド設定

[記事とカテゴリーの構成例](../../examples/fields/articles.tf) では API 間の依存関係と2列のカスタムフィールドを定義しています。新規作成には API 枠を2件使います。拡張フィールドの URL は利用するサービスに合わせて変更してください。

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

## 更新時の安全対策

- 作成・Import 時にサービス ID をリソースの非公開 State に記録します。API キーは記録しません。別サービスの同名 API への切り替えは拒否します。旧バージョンの State には識別情報がないため、最初に元のサービスを指定して `terraform apply -refresh-only` で記録してください。
- フィールドの削除や kind 変更は対象 ID を plan で警告します。カスタム定義とその配下も対象です。警告は削除を禁止しないため、意図した変更か確認してください。API 自体の削除と list / object の切り替えは plan 段階で止めます。
- apply 直前に一覧と詳細を再取得します。plan 後に変更された場合は古い plan を破棄し、管理画面と構成を確認して再度 plan してください。最終 GET から PUT までの変更は検出できません。
- 詳細レスポンスの定義が不完全な場合や未対応の設定を検出した場合は処理を停止します。一覧に対象がなく、かつ詳細 GET が 404 の場合に限り、削除済みと判断します。

## Import

既存 API は対応する構成を記述してから endpoint を指定して取り込みます。意図しない変更がないか plan を確認してください。

```sh
terraform import microcms_api.notes notes
terraform plan
```

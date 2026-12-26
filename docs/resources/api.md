---
page_title: "microcms_api Resource"
description: "microCMS の API 定義とフィールドの作成・更新・Import。"
---

# microcms_api Resource

API のフィールド定義を管理します。既存の定義を読み取るだけなら [microcms_api Data Source](../data-sources/api.md) を使えます。

**保存済みコンテンツがある API は更新できません。** 下書きや、値が空でも保存済みのオブジェクトを含みます。

[Provider の設定](../index.md) に次のリソースを追加すると、必須のテキストフィールドを持つリスト形式の API を作成できます。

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

| 引数 | 必須 | 内容 |
| --- | --- | --- |
| `name` | はい | 管理画面の表示名（1〜300文字） |
| `endpoint` | はい | サービス内で一意のエンドポイント（3〜32文字の半角英小文字・数字・ハイフン・アンダースコア） |
| `type` | はい | `list` または `object`。作成後は変更できません |
| `field` | はい | 表示順に1件以上のフィールドを定義するブロック |
| `custom_field` | いいえ | カスタム定義を宣言するブロック（最大99件） |

## field ブロック

| 属性 | 内容 |
| --- | --- |
| `id` | 必須。同じリスト内で一意の ID（2〜20文字の半角英数字・ハイフン・アンダースコア） |
| `name` | 必須。フィールドの表示名（1〜100文字） |
| `kind` | 必須。下表のフィールド種別 |
| `required` | 入力を必須にするか。既定値は `false` |
| `is_unique` | 重複を禁止するか。既定値は `false`。トップレベルの `text` で最大5件まで有効にできます |
| `description` | 管理画面に表示する説明文 |
| `initial_value` | 文字列の初期値 |
| `reference` | 参照先 API のエンドポイント |
| `options_json` | 種別ごとの設定を `jsonencode` した文字列 |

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

## custom_field ブロック

`id`、`name`、`columns` と1件以上の `field` が必要です。`columns` は1列なら `[["heading", "photo"]]`、2列なら `[["heading"], ["photo"]]` のように指定します。各フィールド ID は1回ずつ含めてください。カスタム定義の中では `kind = "custom"` と `is_unique = true` は使えません。

## 更新時の注意点

[マネジメント API の PUT](https://document.microcms.io/management-api/put-apis) は定義全体を置き換えます。構成から外したフィールドは削除されます。`endpoint` を変更すると API の URL も変わるため、呼び出し元の設定を確認してください。


- 作成・Import 時にサービス ID をリソースの非公開 State に記録します。API キーは記録しません。別サービスの同名 API への切り替えは拒否します。
- フィールドの削除や kind 変更は対象 ID を plan で警告します。カスタム定義とその配下も対象です。警告は削除を禁止しないため、意図した変更か確認してください。API 自体の削除と list / object の切り替えは plan 段階で止めます。
- apply 直前に一覧と詳細を再取得します。plan 後に変更された場合は古い plan を破棄し、管理画面と構成を確認して再度 plan してください。最終 GET から PUT までの変更は検出できません。
- 詳細レスポンスの定義が不完全な場合や未対応の設定を検出した場合は処理を停止します。一覧に対象がなく、かつ詳細 GET が 404 の場合に限り、削除済みと判断します。

## Import

既存 API と同じ定義を HCL に記述し、エンドポイントを ID として指定します。次の例では `notes` を上のリソースに取り込みます。適用前に `terraform plan` で意図しないフィールド削除がないか確認してください。

```sh
terraform import microcms_api.notes notes
terraform plan
```

## 管理対象から外す

API 自体の削除には対応していないため、`terraform destroy` はエラーになります。API を残したまま Terraform の管理から外すには、該当するリソースブロックを構成から外し、`terraform state rm microcms_api.notes` のように対象を指定します。続けて `terraform plan` で再作成が計画されていないことを確認してください。

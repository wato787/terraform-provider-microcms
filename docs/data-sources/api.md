---
page_title: "microcms_api Data Source"
description: "エンドポイントを指定してスキーマを取得します。"
---

# microcms_api Data Source

「API情報の取得」権限で [一覧](https://document.microcms.io/management-api/get-api-list) と [詳細](https://document.microcms.io/management-api/get-api-info) を読み取ります。API は変更しません。定義は Terraform の State に保存されます。

```hcl
data "microcms_api" "articles" {
  endpoint = "articles"
}

output "article_fields" {
  value = [for field in data.microcms_api.articles.fields : field.id]
}

output "layouts" {
  value = { for field in data.microcms_api.articles.custom_fields : field.id => field.columns }
}
```

## 引数

`endpoint`（必須、文字列）に既存 API のエンドポイントを指定します。一覧に見つからなければ、サービス ID、エンドポイント、API キーの権限を確認してください。

## 出力

| 属性 | 内容 |
| --- | --- |
| `name` | API の表示名 |
| `type` | `list` または `object` |
| `fields` | 表示順のフィールド定義 |
| `custom_fields` | `id`、`name`、`columns`、`fields` を持つカスタム定義のリスト。未定義なら空リスト |

`fields` の各要素は [Resource の field ブロック](../resources/api.md#field-ブロック) と同じ属性を持ちます。`id`、`name`、`kind`、`description`、`initial_value`、`reference`、`options_json` は文字列、`required` と `is_unique` は真偽値です。未設定の任意属性は null になり得ます。`options_json` は既定値を正規化しているため、生のレスポンスと異なる場合があります。参照するときは `try(jsondecode(field.options_json), {})` で未設定を扱えます。

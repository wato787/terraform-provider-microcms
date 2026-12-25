---
page_title: "microcms_apis Data Source"
description: "サービス内の API 一覧を取得します。"
---

# microcms_apis Data Source

「API情報の取得」権限が必要です。引数はありません。[一覧 GET](https://document.microcms.io/management-api/get-api-list) のみを使います。

```hcl
data "microcms_apis" "all" {}

output "api_types" {
  value = { for api in data.microcms_apis.all.apis : api.endpoint => api.type }
}
```

## 出力

`apis` は endpoint の昇順で並ぶリストです。0件なら空リストを返します。各要素に以下の文字列が含まれます。

| 属性 | 内容 |
| --- | --- |
| `endpoint` | サービス内のエンドポイント |
| `name` | API の表示名 |
| `type` | `list` または `object` |

フィールドの構成は [microcms_api](api.md) で取得できます。

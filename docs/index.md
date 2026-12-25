---
page_title: "microCMS Provider"
description: "microCMS API のスキーマを管理する非公式 Terraform Provider。"
---

# microCMS Provider

個人開発の非公式 Provider です。Terraform Registry 未公開のため、[ローカル導入手順](../README.md#ローカルで試す) を利用してください。

```hcl
terraform {
  required_providers {
    microcms = {
      source = "wato787/microcms"
    }
  }
}

# Set MICROCMS_SERVICE_ID and MICROCMS_API_KEY in your environment.
provider "microcms" {}
```

## 設定

[設定例](../examples/provider/main.tf) では環境変数から値を読み込みます。

| HCL | 環境変数 | 内容 |
| --- | --- | --- |
| `service_id` | `MICROCMS_SERVICE_ID` | ドメインを含まないサービス ID |
| `api_key` | `MICROCMS_API_KEY` | マネジメント API キー。環境変数を推奨 |

HCL の指定を優先し、省略時に環境変数を使います。キーをリポジトリに保存しないでください。`terraform validate` では接続やキーの有効性は確認できません。

## 権限と操作

| 操作 | マネジメント API の権限 |
| --- | --- |
| [一覧](data-sources/apis.md)・[詳細](data-sources/api.md)・Import | API情報の取得 |
| [Resource](resources/api.md) の作成 | API情報の取得、APIの作成 |
| Resource の更新 | API情報の取得、APIの更新 |

更新できるのは、下書きを含め保存済みコンテンツが0件の API に限られます。フィールドを省略すると削除されます。API 自体の削除はできません。

---
page_title: "microCMS Provider"
description: "microCMS API のスキーマを管理する非公式 Terraform Provider。"
---

# microCMS Provider

[GitHub Release からのインストール手順](../README.md#github-release-からインストールする) に従って、Terraform のローカルミラーを準備してください。

```hcl
terraform {
  required_providers {
    microcms = {
      source  = "wato787/microcms"
      version = "0.1.1"
    }
  }
}

provider "microcms" {}
```

## 設定

[設定例](../examples/provider/main.tf) では環境変数から値を読み込みます。

| HCL | 環境変数 | 内容 |
| --- | --- | --- |
| `service_id` | `MICROCMS_SERVICE_ID` | ドメインを含まないサービス ID |
| `api_key` | `MICROCMS_API_KEY` | マネジメント API キー。環境変数を推奨 |

HCL の指定を優先し、省略時に環境変数を使います。Provider は `.env` を自動では読み込みません。キーを構成ファイルやリポジトリに保存しないでください。

Bash では次のようにキーを画面やコマンド履歴に残さず入力できます。`your-service-id` を利用するサービスの ID に置き換えてください。

```bash
export MICROCMS_SERVICE_ID=your-service-id
read -rs -p 'microCMS API key: ' MICROCMS_API_KEY
echo
export MICROCMS_API_KEY
```

`terraform validate` は構成だけを検査します。接続と権限は [API 一覧の読み取り](../README.md#api-一覧を読み取る) で確認できます。

## 権限と操作

| 操作 | マネジメント API の権限 |
| --- | --- |
| [一覧](data-sources/apis.md)・[詳細](data-sources/api.md)・Import | API情報の取得 |
| [Resource](resources/api.md) の作成 | API情報の取得、APIの作成 |
| Resource の更新 | API情報の取得、APIの更新 |

更新条件と削除の制約は [Resource の更新時の注意点](resources/api.md#更新時の注意点) を参照してください。

## 通信エラー

[マネジメント API](https://document.microcms.io/management-api/introduction) の一覧・詳細取得、作成、更新を Go クライアントで扱います。GET が HTTP 429 を返した場合のみ最大2回再試行します。Retry-After が10秒を超えるときは待たずにエラーを返します。POST と PUT は自動再送しません。

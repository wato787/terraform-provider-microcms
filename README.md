# terraform-provider-microcms

[![CI](https://github.com/wato787/terraform-provider-microcms/actions/workflows/ci.yml/badge.svg)](https://github.com/wato787/terraform-provider-microcms/actions/workflows/ci.yml)

microCMS の API 定義を Terraform で管理する非公式 Provider です。既存のスキーマを読み取るほか、API の作成・更新・インポートができます。

**更新できるのは、下書きを含めて保存済みコンテンツが0件の API だけです。** 更新は定義全体を置き換えるため、構成から外したフィールドは削除されます。API 自体の削除には対応していません。

| 目的 | ドキュメント | 設定例 |
| --- | --- | --- |
| 接続先と認証を設定する | [Provider](docs/index.md) | [設定](examples/provider/main.tf) |
| 全15種のフィールドを管理する | [microcms_api Resource](docs/resources/api.md) | [基本](examples/resources/microcms_api/resource.tf)・[参照とカスタム定義](examples/fields/articles.tf) |
| スキーマを読み取る | [microcms_api Data Source](docs/data-sources/api.md) | [読み取り例](examples/data-sources/read.tf) |
| API を列挙する | [microcms_apis Data Source](docs/data-sources/apis.md) | [読み取り例](examples/data-sources/read.tf) |

## GitHub Release からインストールする

[GitHub Release v0.1.1](https://github.com/wato787/terraform-provider-microcms/releases/tag/v0.1.1) の ZIP を Terraform のローカルミラーからインストールできます。Terraform Registry には未公開です。Go は不要です。

### 1. Provider を指定する

空の作業ディレクトリに以下の `main.tf` を作成します。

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

### 2. ZIP を取得して検証する

`terraform version` の `on` に続く値を確認してください。以下は macOS（Apple Silicon）の例です。Intel Mac は `darwin_amd64`、Linux は `linux_amd64` または `linux_arm64` に `target` を変更します。

<details>
<summary>macOS / Linux のダウンロード・照合コマンド</summary>

```sh
(
  set -eu
  version=0.1.1
  target=darwin_arm64
  base="https://github.com/wato787/terraform-provider-microcms/releases/download/v$version"
  prefix="terraform-provider-microcms_${version}"
  zip="${prefix}_${target}.zip"
  sums="${prefix}_SHA256SUMS"
  tmp=$(mktemp -d)
  curl -fLsS "$base/$zip" -o "$tmp/$zip"
  curl -fLsS "$base/$sums" -o "$tmp/$sums"
  (
    cd "$tmp"
    awk -v file="$zip" '$2 == file' "$sums" > selected.sha256
    if command -v sha256sum >/dev/null; then
      sha256sum -c selected.sha256
    else
      shasum -a 256 -c selected.sha256
    fi
  )
  dest=".terraform-mirror/registry.terraform.io/wato787/microcms"
  mkdir -p "$dest"
  mv "$tmp/$zip" "$dest/"
  rm "$tmp/$sums" "$tmp/selected.sha256"
  rmdir "$tmp"
)
```

</details>

Windows では `windows_amd64` または `windows_arm64` の ZIP と `terraform-provider-microcms_0.1.1_SHA256SUMS` を Release から取得します。PowerShell で `Get-FileHash -Algorithm SHA256 <ZIPのパス>` を実行し、該当ファイルのハッシュと照合してください。一致したら `.terraform-mirror/registry.terraform.io/wato787/microcms` を作成し、ZIP を置きます。

どの環境でも ZIP は展開せず、ファイル名も変更しません。

### 3. Terraform で初期化する

照合に成功したら、`main.tf` のあるディレクトリで実行します。ここまでは microCMS の認証情報は不要です。

```sh
terraform init -plugin-dir=./.terraform-mirror
terraform validate
```

この配布物は未署名のため、インストール時に `unauthenticated` と表示されます。SHA-256 の照合はファイルの破損を検出するためのものです。また、ロックファイルには実行環境のチェックサムだけが記録されるため、`Incomplete lock file information for providers` という警告が出る場合があります。

`-plugin-dir` を指定すると、Terraform は他の Provider も指定先から探します。この例は microCMS 単独の構成用です。

## API 一覧を読み取る

「API情報の取得」権限を持つキーを用意し、[Provider の設定](docs/index.md) に従って環境変数 `MICROCMS_SERVICE_ID` と `MICROCMS_API_KEY` を設定します。上の `main.tf` に以下を追記して `terraform plan` を実行すると、既存 API を変更せずにエンドポイントの一覧を確認できます。

```hcl
data "microcms_apis" "all" {}

output "endpoints" {
  value = [for api in data.microcms_apis.all.apis : api.endpoint]
}
```

既存 API の管理を始める場合は、[インポート手順](docs/resources/api.md#import) を参照してください。

## 開発

- [ビルドとテスト](docs/development.md)
- [配布物の検証とリリース](docs/releasing.md)
- [MIT License](LICENSE)

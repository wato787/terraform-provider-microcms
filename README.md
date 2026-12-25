# terraform-provider-microcms

microCMS の API 定義を Terraform で管理するための非公式・個人開発プロジェクトです。microCMS 公式とは関係ありません。公式版が登場した際はそちらを案内し、開発を終了する予定です。

[![CI](https://github.com/wato787/terraform-provider-microcms/actions/workflows/ci.yml/badge.svg)](https://github.com/wato787/terraform-provider-microcms/actions/workflows/ci.yml)

microCMS の API 定義を Terraform で作成・取得・更新・Import できます。[GitHub Release からインストール](#github-release-からインストールする)できます。Terraform Registry には公開していません。

**更新は下書きを含めて保存済みコンテンツが0件の API に限られます。** 更新は全体置換です。省略したフィールドは削除されます。API 自体の削除はサポートしていません。

| 目的 | ドキュメント | 設定例 |
| --- | --- | --- |
| 接続先と認証を設定する | [Provider](docs/index.md) | [設定](examples/provider/main.tf) |
| 全15種のフィールドを管理する | [microcms_api Resource](docs/resources/api.md) | [基本](examples/resources/microcms_api/resource.tf)・[参照とカスタム定義](examples/fields/articles.tf) |
| スキーマを読み取る | [microcms_api Data Source](docs/data-sources/api.md) | [読み取り例](examples/data-sources/read.tf) |
| API を列挙する | [microcms_apis Data Source](docs/data-sources/apis.md) | [読み取り例](examples/data-sources/read.tf) |

## GitHub Release からインストールする

[GitHub Release v0.1.0](https://github.com/wato787/terraform-provider-microcms/releases/tag/v0.1.0) の ZIP を Terraform のローカルミラーからインストールできます。Go は不要です。

### 1. Provider を指定する

空の作業ディレクトリに以下の `main.tf` を作成します。

```hcl
terraform {
  required_providers {
    microcms = {
      source  = "wato787/microcms"
      version = "0.1.0"
    }
  }
}

provider "microcms" {}
```

### 2. ZIP を取得して検証する

`terraform version` の `on` に続く値を確認してください。以下は macOS（Apple Silicon）の例です。Intel Mac は `darwin_amd64`、Linux は `linux_amd64` または `linux_arm64` に `target` を変更します。

```sh
(
  set -eu
  version=0.1.0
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

Windows では `windows_amd64` または `windows_arm64` の ZIP と `terraform-provider-microcms_0.1.0_SHA256SUMS` を上記の Release から取得します。PowerShell の `Get-FileHash -Algorithm SHA256` で ZIP のハッシュを照合し、一致したら`.terraform-mirror/registry.terraform.io/wato787/microcms`を作成して ZIP を置きます。どの環境でも ZIP は展開せず、ファイル名も変更しません。

### 3. Terraform で初期化する

照合に成功したら、`main.tf` のあるディレクトリで実行します。ここまでは microCMS の認証情報は不要です。

```sh
terraform init -plugin-dir=./.terraform-mirror
terraform validate
```

この配布物は未署名のため、インストール時に `unauthenticated` と表示されます。SHA-256 の照合はファイルの破損を検出するためのものです。また、ロックファイルには実行環境のチェックサムだけが記録されるため、`Incomplete lock file information for providers` という警告が出る場合があります。

`-plugin-dir` を指定すると、Terraform は他の Provider も指定先から探します。この例は microCMS 単独の構成用です。実際の API に接続するときは [認証用の環境変数](docs/index.md) を設定してください。

## ローカルで試す

Go 1.25 以上と Terraform CLI を用意してください。以下は macOS / Linux 向けです。CI の Terraform は 1.13.1 です。認証情報なしで設定例を検証できます。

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

既存 API を読み取る場合は上の `cp` を `cp examples/data-sources/*.tf "$tmp/"` に変更し、[環境変数](docs/index.md) を設定してから `terraform -chdir="$tmp" plan -var='endpoint=articles'` を実行します。`articles` は実際の endpoint に置き換えてください。継続して管理する場合は State を一時ディレクトリに置かず、永続的な作業先を使ってください。

## 接続確認（読み取り専用）

マネジメント API の「API情報の取得」権限を有効にします。リポジトリ直下に Git 管理外の `.env` を作成し、次の値を引用符なしで指定します。

```dotenv
MICROCMS_SERVICE_ID=your-service-id
MICROCMS_API_KEY=
```

キーを入力して保存し、`./scripts/check-connection.sh` を実行します。API 一覧を取得し、1件以上あれば先頭のスキーマも取得します。API の作成・変更は行いません。空でない環境変数が優先されます。`.env` を読むのはこのスクリプトのみです。Terraform から使う場合は環境変数を設定してください。

[マネジメント API](https://document.microcms.io/management-api/introduction) の一覧・詳細取得、作成、更新を Go クライアントで扱います。GET が HTTP 429 を返した場合のみ最大2回再試行します。Retry-After が10秒を超えるときは待たずにエラーを返します。POST と PUT は自動再送しません。

## 開発・配布

```sh
go test -race ./...
go vet -tags live ./...
terraform fmt -check -recursive examples
```

- [配布物の検証とリリース手順](docs/releasing.md)
- [初期の仕様調査と検証用 API を作成するテスト](docs/phase-0.md)
- [MIT License](LICENSE)

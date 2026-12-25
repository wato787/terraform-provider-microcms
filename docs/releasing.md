# 配布物の検証とリリース

## 公開せずに検証する

Go 1.25 以上、GoReleaser OSS v2.20.7、Terraform CLI、Python 3 を用意し、macOS または Linux のリポジトリ直下で実行します。microCMS の認証情報は不要です。`--clean` は以前の `dist/` を消去します。

```sh
goreleaser check
goreleaser release --snapshot --clean
./scripts/verify-packages.sh
```

Linux、macOS、Windows の amd64 / arm64 向け ZIP と SHA-256 一覧を生成します。検証スクリプトは6個の ZIP のハッシュと内容を確認し、実行環境に対応するバイナリを一時ミラーへ展開します。そのバイナリで Provider、基本 Resource、全フィールド、Data Sources の各例を初期化し、`terraform validate` を実行します。開発版は一時構成でバージョンを完全一致に固定します。

[CI](../.github/workflows/ci.yml) は main への push と PR で実行されます。実サービスに接続するテストは含みません。リリース時にも同じ検証を行います。

## GitHub Release の下書きを作る場合

1. main の CI が成功し、README と設定例が対象バージョンに合っていることを確認します。
2. 配布を決めたコミットに `vX.Y.Z` 形式のタグを付けて push します。これが [Draft release](../.github/workflows/release.yml) の起動条件です。
3. CI の成功後、GoReleaser が GitHub Release の下書きに6個の ZIP と SHA-256 一覧を添付します。書き込み権限は下書き作成ジョブだけに付与します。
4. 下書きの対象コミット、バージョン、変更点、互換性、添付ファイルを確認します。添付ファイルを同じディレクトリに置き、`shasum -a 256 -c *_SHA256SUMS` で確認できます。公開は GitHub 上で手動で行います。

タグ自体は公開リポジトリ上で見えるようになります。下書きは自動公開されません。Terraform Registry への登録と署名はこの手順に含めていません。チェックサムは破損検出用です。

# terraform-provider-microcms

microCMS の API 定義を Terraform で管理するための非公式・個人開発プロジェクトです。microCMS 公式とは関係ありません。公式版が登場した際はそちらを案内し、開発を終了する予定です。

現在は [Phase 0（スキーマ変換の検証）](docs/phase-0.md) です。Provider 本体はまだ利用できません。Registry 未公開です。

## 開発

Go 1.24 以上で、認証情報なしで実行できます。

```sh
go test ./...
go vet -tags live ./...
```

## v0.1 の予定

1. Provider の初期化と認証
2. マネジメント API クライアント
3. `microcms_api` の作成、読み取り、更新、Import
4. 参照、カスタムフィールドなどへの対応
5. 意図しない上書きの防止と Terraform の差分検証
6. 単体・一覧のデータソース
7. ドキュメントとリリース準備

[MIT License](LICENSE)

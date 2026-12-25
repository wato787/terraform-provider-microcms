# Phase 0 — テキストフィールドの往復検証

2026-12-26 時点。公式仕様とローカルテストに基づく設計案。Phase 3 で list 型の API と text フィールドを使い、実サービスで作成、フィールド追加、別の State への Import を実施。各操作後の terraform plan で差分がないことを確認した。

## 読み取りと書き込み

| 操作 | 変換方針 |
| --- | --- |
| [一覧 GET](https://document.microcms.io/management-api/get-api-list) | apis から endpoint が一致する1件の name、endpoint、type を取得する。 |
| [詳細 GET](https://document.microcms.io/management-api/get-api-info) | apiFields と customFields を取得する。JSON のキー順は無視し、配列の順序は保つ。 |
| [POST](https://document.microcms.io/management-api/post-apis) | 基本情報と配列を合わせて送る。追加課金を許可するオプションは付けない。 |
| [PUT](https://document.microcms.io/management-api/put-apis) | 変更前の endpoint に定義全体を送る。成功後は変更後の endpoint で読み直す。 |

Import の ID は endpoint とする。サービスは Provider 設定で特定する。一覧と詳細が食い違う場合は更新を止める。権限不足や通信失敗を削除とみなさない。

## ローカルで確認したこと

- 合成した一覧・詳細レスポンスから、最小の作成リクエストを復元できる。
- text の required と isUnique は省略と false を同一視する。description と initialValue は null と省略を同一視し、空文字は区別する。customFields の省略は空配列に揃える。
- フィールド順と明示した値を保持する。未対応の種別、未知のプロパティ、空でないカスタム定義、未対応の検証設定は変換を拒否する。

これは Go の変換テストであり、Terraform CLI による検証は上記のとおり別途実施した。

## 更新の制約

下書きなどを含む保存済みコンテンツが1件でもあると PUT できない。object は値が空でも保存済みなら対象外。type の変更は plan で拒否し、削除・再作成に置き換えない。API 自体の削除は[公開されている操作一覧](https://document.microcms.io/management-api/introduction)にないため、destroy はエラーにする。

PUT で省略したフィールドは消える。実装時は plan 時点の定義を更新直前の GET と比較し、不一致なら再計画を求める。GET と PUT の間の同時編集までは防げない。

## 検証用サービスでの確認手順

**実行ごとに API 枠を1つ使用する。** 検証専用サービスの環境変数 MICROCMS_SERVICE_ID と MICROCMS_API_KEY を設定する。必要な権限は API 情報の取得、作成、更新。キーはファイルに保存しない。

```sh
MICROCMS_CREATE_TEST_API=1 go test -tags live -count=1 -v -run '^TestLive$' ./internal/phase0
```

ランダムな tfprobe- 接頭辞の API を POST し、一覧と詳細の GET で照合する。続いて summary を PUT で追加し、再度照合する。既存 API を指定する機能はない。途中で失敗した場合もログに出た endpoint を管理画面で確認し、作成された検証用 API を手動で削除する。

完了条件は上記の実測で作成・更新直後の値が一致し、差異があれば変換規則とテストに反映されること。リネーム、参照先の識別子、カスタム定義の変換はこの最小テストの対象外。

# JOJIハウス管理システム

姫雛ガジェット研究所の作業場「**JOJIハウス**」の、入退室と入場料を管理するシステムのバックエンド（Web API）です。

## できること

- **入退室の記録**: 会員カードのバーコードで打刻し、在室メンバーと入退室ログを管理
- **入場可能回数の管理**: 利用した日数分を消費。日付は午前1時に切り替わり、同じ日の再入場では減らない。`house-admin` ロールは対象外
- **支払いの記録**: 回数券の購入などを記録し、月ごとに集計
- **Discord通知**: 入退室のお知らせと、24時間を超えて在室しているメンバーがいるときの管理者向けアラート
- **バックアップ**: 1時間ごとにDBをNASへ保存

## 構成

- **API**: Go / Gin
- **PostgreSQL**: ユーザー、ロール、在室メンバー
- **MongoDB**: 入退室、入場可能回数、支払いのログ

関連リポジトリ

- [jojihouse-system-web](https://github.com/jojilab/jojihouse-system-web): Web画面（非公開）
- [jojihouse-entrance-kiosk](https://github.com/jojilab/jojihouse-entrance-kiosk): 玄関の打刻端末

## 開発環境

DockerとMakeが必要です。Web画面も使う場合は、`jojihouse-system-web` を同じ階層にcloneしてください。

```sh
git clone git@github.com:jojilab/jojihouse-system.git
git clone git@github.com:jojilab/jojihouse-system-web.git
cd jojihouse-system
cp .env.sample .env
make dev
```

Discordに通知しない場合は、`.env` の `WEBHOOK_URL` と `WEBHOOK_HOUSE_ADMIN_URL` を空にします。

- Web画面: http://localhost:1024
- API: http://localhost:8080
- pgweb（PostgreSQLの閲覧）: http://localhost:8081
- API仕様書（Swagger UI）: http://localhost:8082

Goのコードは、保存すると自動で再ビルドされます。停止は `make dev/down` です。

最初はユーザーがいないので、登録してから打刻を試します。

```sh
curl -X POST localhost:8080/users -H 'Content-Type: application/json' \
  -d '{"name":"テスト","barcode":"12345670","remaining_entries":10}'

curl -X POST localhost:8080/entrance -H 'Content-Type: application/json' \
  -d '{"barcode":"12345670","type":"auto"}'
```

テスト（Goが必要です）

```sh
cd jojihouse-system && go test ./...
```

## 本番環境

`.env` を本番用の値にして起動します。バックアップ先のNASに接続できないと、`make up` は失敗します。

- `make up`: ビルドして起動
- `make down`: 停止
- `make deploy`: リモートに更新があれば、停止、pull、起動まで行う
- `make dump`: DBを今すぐバックアップ

APIのログは `log/jojihouse/` に出力されます。

> [!WARNING]
> - APIには認証がありません。インターネットに公開せず、LAN内で使ってください。
> - 開発用と本番用は、同じコンテナ名と `data/` を使います。本番機で `make dev` を実行しないでください。

## 仕様

- API: [`docs/swagger.yaml`](docs/swagger.yaml)（開発環境ではSwagger UIで見られます）
- PostgreSQLのスキーマ: [`script/db-init/postgres`](script/db-init/postgres)
- MongoDBのデータ構造: [`jojihouse-system/internal/model`](jojihouse-system/internal/model)
- 環境変数: [`.env.sample`](.env.sample)

`docs/swagger.yaml` は、`jojihouse-system/api/handler` のコメントから生成しています。直接編集せず、APIを変更したらコメントも直して再生成してください（Goが必要です）。

```sh
cd jojihouse-system && make swag
```

## ライセンス

[GPL-3.0](LICENSE)

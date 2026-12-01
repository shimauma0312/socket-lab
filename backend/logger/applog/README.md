# applog: ログの収集とリアルタイム配信

受け取ったログを `logs.db`(SQLite)に保存し、`/ws/logs` に接続中の閲覧者へ配信する。
閲覧者に届くのは接続した時点以降のログだけ。

## ログを送る

`POST /api/logs`(`Authorization: Bearer <LOG_INGEST_TOKEN>` が必要)

```bash
curl -X POST http://localhost:18080/api/logs \
  -H 'Authorization: Bearer dev-log-token' \
  -H 'Content-Type: application/json' \
  -d '{"app":"order-api","level":"error","message":"DB接続に失敗","context":{"order_id":123}}'
```

| 項目 | 必須 | 内容 |
|---|---|---|
| `app` | ○ | アプリ名 |
| `level` | ○ | `debug` / `info` / `warn` / `error` / `fatal` |
| `message` | ○ | 本文 |
| `context` | | 任意のJSONオブジェクト |
| `occurred_at` | | 発生時刻(RFC 3339)。省略時は受信時刻 |

成功すると `201` と保存したログを返す。1件は64KBまで。

## 閲覧する

ログインして `/logs` を開き、Connect を押す。

## 仮ログを生成する

`/logs` の「仮ログ生成」で、ランダムなログを1件ずつ保存できる(実装は `backend/logger/loggen`)。
アプリ名が `demo-` で始まり、`context` に `"generated": true` が入る。

消すときは次のSQLを `logs.db` に対して実行する。

```sql
DELETE FROM log_entries WHERE json_extract(context, '$.generated') = 1;
```

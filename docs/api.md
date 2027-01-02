# REST API リファレンス

stay-watch-slackbotのREST APIドキュメント。

## 目次

- [REST API リファレンス](#rest-api-リファレンス)
  - [目次](#目次)
  - [Status API](#status-api)
    - [GET /api/statuses](#get-apistatuses)
      - [リクエスト](#リクエスト)
      - [レスポンス (HTTP 200 OK)](#レスポンス-http-200-ok)
      - [使用例](#使用例)
    - [POST /api/statuses](#post-apistatuses)
      - [リクエスト](#リクエスト-1)
      - [パラメータ](#パラメータ)
      - [レスポンス (HTTP 201 Created)](#レスポンス-http-201-created)
      - [使用例](#使用例-1)
  - [Event API](#event-api)
    - [GET /api/events](#get-apievents)
      - [リクエスト](#リクエスト-2)
      - [パラメータ](#パラメータ-1)
      - [レスポンス (HTTP 200 OK)](#レスポンス-http-200-ok-1)
      - [使用例](#使用例-2)
    - [GET /api/events/{id}/probability](#get-apieventsidprobability)
      - [リクエスト](#リクエスト-3)
      - [パラメータ](#パラメータ-2)
      - [レスポンス (HTTP 200 OK)](#レスポンス-http-200-ok-2)
      - [使用例](#使用例-3)
  - [Log API](#log-api)
    - [POST /api/logs](#post-apilogs)
      - [リクエスト](#リクエスト-4)
      - [パラメータ](#パラメータ-3)
      - [レスポンス (HTTP 201 Created)](#レスポンス-http-201-created-1)
      - [部分成功時](#部分成功時)
      - [時刻の扱い](#時刻の扱い)
      - [バリデーション](#バリデーション)
      - [使用例](#使用例-4)
  - [Board API](#board-api)
    - [GET /api/board](#get-apiboard)
    - [GET /api/board/notify](#get-apiboardnotify)
    - [PUT /api/board/notify](#put-apiboardnotify)
    - [GET /api/board/notify/log](#get-apiboardnotifylog)
    - [GET /api/schedule](#get-apischedule)
  - [Slack Command API](#slack-command-api)
    - [POST /slack/command/add_event_image](#post-slackcommandadd_event_image)
      - [リクエスト](#リクエスト-6)
      - [レスポンス](#レスポンス)

---

## Status API

### GET /api/statuses

ステータス一覧を取得する。

#### リクエスト

```sh
GET /api/statuses
```

#### レスポンス (HTTP 200 OK)

```json
{
  "data": [
    {
      "ID": 1,
      "CreatedAt": "2025-01-01T00:00:00Z",
      "UpdatedAt": "2025-01-01T00:00:00Z",
      "DeletedAt": null,
      "Name": "start"
    },
    {
      "ID": 2,
      "CreatedAt": "2025-01-01T00:00:00Z",
      "UpdatedAt": "2025-01-01T00:00:00Z",
      "DeletedAt": null,
      "Name": "end"
    }
  ]
}
```

#### 使用例

```bash
curl http://localhost:8085/api/statuses
```

---

### POST /api/statuses

ステータスを一括登録する。

#### リクエスト

```sh
POST /api/statuses
Content-Type: application/json
```

```json
{
  "names": ["start", "end", "pause"]
}
```

#### パラメータ

| フィールド | 型 | 必須 | 説明 |
| ----- | ----- | ----- | ----- |
| names | string[] | Yes | ステータス名の配列（1件以上必須） |

#### レスポンス (HTTP 201 Created)

```json
{
  "message": "batch registration completed",
  "data": [
    {
      "ID": 1,
      "CreatedAt": "2025-01-01T00:00:00Z",
      "UpdatedAt": "2025-01-01T00:00:00Z",
      "DeletedAt": null,
      "Name": "start"
    }
  ],
  "errors": {
    "end": "status already exists"
  }
}
```

#### 使用例

```bash
curl -X POST http://localhost:8085/api/statuses \
  -H "Content-Type: application/json" \
  -d '{"names": ["start", "end", "pause"]}'
```

---

## Event API

### GET /api/events

イベント一覧を取得する。`id` または `game_type` を指定すると絞り込みができる。

#### リクエスト

```sh
GET /api/events
GET /api/events?id=5
GET /api/events?game_type=digital
```

#### パラメータ

| パラメータ | 型 | 必須 | 説明 |
| ----- | ----- | ----- | ----- |
| id | uint | No | 指定したIDのイベント1件のみを取得する |
| game_type | string | No | `digital` または `analog` を指定し、その分類のイベントのみに絞り込む |

`id` と `game_type` を同時に指定した場合は `id` が優先される。いずれも指定しない場合は全件を返す。

#### レスポンス (HTTP 200 OK)

全件・`game_type` 指定時（配列）:

```json
{
  "data": [
    {
      "ID": 2,
      "CreatedAt": "2026-01-20T03:52:00.051Z",
      "UpdatedAt": "2026-01-20T03:52:00.051Z",
      "DeletedAt": null,
      "Name": "大乱闘スマッシュブラザーズ",
      "MinNumber": 3,
      "GameTypeID": 1,
      "GameType": {
        "ID": 1,
        "Name": "digital"
      }
    }
  ]
}
```

`id` 指定時（単一オブジェクト）:

```json
{
  "data": {
    "ID": 5,
    "Name": "カタン(スタンダート)",
    "MinNumber": 3,
    "GameTypeID": 2,
    "GameType": {
      "ID": 2,
      "Name": "analog"
    }
  }
}
```

`id` に該当するイベントが存在しない場合は `404 Not Found`、`game_type` に `digital`/`analog` 以外を指定した場合は `400 Bad Request` を返す。

#### 使用例

```bash
curl http://localhost:8085/api/events
curl "http://localhost:8085/api/events?id=5"
curl "http://localhost:8085/api/events?game_type=analog"
```

---

### GET /api/events/{id}/probability

指定したイベントの発生確率を取得する。

#### リクエスト

```sh
GET /api/events/{id}/probability?weekday=0&time=12:00
```

#### パラメータ

| パラメータ | 型 | 必須 | 説明 |
| ----- | ----- | ----- | ----- |
| id | uint | Yes | イベントID（パスパラメータ） |
| weekday | int | Yes | 曜日（0=月曜日, 6=日曜日） |
| time | string | No | 時刻（JST、形式: `HH:MM`、デフォルト: 現在時刻） |

#### レスポンス (HTTP 200 OK)

```json
{
  "event_id": 1,
  "weekday": 0,
  "time": "12:00",
  "probability": 0.75
}
```

#### 使用例

```bash
curl "http://localhost:8085/api/events/1/probability?weekday=0&time=12:00"
```

---

## Log API

### POST /api/logs

外部システムからログを一括登録する。

#### リクエスト

```sh
POST /api/logs
Content-Type: application/json
```

```json
{
  "logs": [
    {
      "event_id": "3",
      "status_id": 1,
      "event_time": "2025-11-24T17:40:26+09:00",
      "room_users": [1001, 1002],
      "participate_users": [1001]
    },
    {
      "event_id": "3",
      "status_id": 2,
      "event_time": "2025-11-24T17:42:26+09:00",
      "room_users": [],
      "participate_users": []
    }
  ]
}
```

#### パラメータ

| フィールド | 型 | 必須 | 説明 |
| ----- | ----- | ----- | ----- |
| logs | array | Yes | ログエントリの配列（1件以上必須） |
| logs[].event_id | string | Yes | イベント識別子（events.id に対応） |
| logs[].status_id | uint | Yes | ステータスID（statuses テーブルに存在する必要あり） |
| logs[].event_time | string | Yes | イベント発生日時（JST、RFC3339形式: `2006-01-02T15:04:05+09:00`） |
| logs[].room_users | int64[] | No | 在室メンバの stay_watch_id の配列（省略可） |
| logs[].participate_users | int64[] | No | 参加メンバの stay_watch_id の配列（省略可） |

#### レスポンス (HTTP 201 Created)

```json
{
  "message": "batch registration completed",
  "data": [
    {
      "ID": 1,
      "CreatedAt": "2025-11-24T17:40:26+09:00",
      "UpdatedAt": "2025-11-24T17:40:26+09:00",
      "DeletedAt": null,
      "EventTime": "2025-11-24T17:40:26+09:00",
      "EventID": 3,
      "Event": {},
      "StatusID": 1,
      "Status": {}
    }
  ],
  "errors": {}
}
```

#### 部分成功時

一部のログが登録に失敗した場合でも、成功したログは登録され、エラーは `errors` フィールドに返される。

```json
{
  "message": "batch registration completed",
  "data": [...],
  "errors": {
    "1": "event_id 999 not found",
    "3": "status_id 100 not found"
  }
}
```

`errors` のキーは入力配列のインデックス（0始まり）。

#### 時刻の扱い

| 処理 | タイムゾーン |
| ----- | ----- |
| 入力 | JST（日本標準時） |
| 保存 | JST |
| 出力 | JST |

システム全体でJSTに統一しています。

例:

- 入力: `2025-11-24T17:40:26+09:00` (JST)
- 保存/出力: `2025-11-24T17:40:26+09:00` (JST)

#### バリデーション

1. `event_id` が events テーブルの `id` カラムに存在すること
2. `status_id` が statuses テーブルに存在すること
3. `event_time` が RFC3339 形式（`+09:00` など UTC オフセット付き）であること
4. `room_users`・`participate_users` の各 stay_watch_id が users テーブルに存在すること

#### 使用例

```bash
curl -X POST http://localhost:8085/api/logs \
  -H "Content-Type: application/json" \
  -d '{
    "logs": [
      {
        "event_id": "3",
        "status_id": 1,
        "event_time": "2025-11-24T17:40:26+09:00",
        "room_users": [1001, 1002],
        "participate_users": [1001]
      },
      {
        "event_id": "3",
        "status_id": 2,
        "event_time": "2025-11-24T17:42:26+09:00",
        "room_users": [],
        "participate_users": []
      }
    ]
  }'
```

---

## Board API

ダッシュボード（`GET /api/board`、共有モニターの moment-board）と PC・モバイルの画面（`GET /api/schedule`）の表示データ、ダッシュボードの通知のあり・なし（`/api/board/notify`）。予測は stay-watch-predict v0.3.0 で、活動の確率はその時間帯に 20 分以上続けて行われる確率（実施中）。関心者の在室による補正はしない。

### GET /api/board

今日の、現在時刻から最大 4 時間ぶん（11〜19 時）の列。11 時より前は 11 時始まり、19 時を超える列は出さない（夜間は空配列）。

| 項目 | 中身 | 設定（環境変数、既定） |
| --- | --- | --- |
| `hours[].playLevel` | 帯の段（0〜3）。遊び全体（グループ「遊び」）の実施中の確率を区切る | `BOARD_PLAY_LEVELS`（`0.10,0.20,0.30`） |
| `hours[].recommended` | おすすめの活動：個別の活動の実施中の確率の高い順に上位 N 件、下限未満は出さない | `BOARD_TOP_N`（3）、`BOARD_ICON_FLOOR`（0.10） |
| `hours[].members` | 遊びに参加できそうな人：遊びのどれかの活動に関心を登録していて、その時間帯の在室確率が 0.5 以上の人（高い順）。在室確率は今日の状況（在室中・一時退室中・まだ来ていない・もう来ない）で補正する | `BOARD_ABSENT_THRESHOLD`（0.2） |
| `hours[].ongoing` | 今の列（`isNow`）だけ。今行われている活動（今日の活動ログの実績）と、始まった時刻、参加者（途中で加わった人も）。終了の記録がない活動はその日の終わりまで、中断（pose）中も続いているとする | — |
| `notice` | 通知。出していないときは `null`。画面は `id` が変わったら通知（動画）を出す | 下の「通知」 |

値は論文用の検証（評価期間 2026-10-01〜12-25）で決めた。backend から予測を取れないときは `members` を空にして返す。

#### 通知

slackbot が毎分判定し、1 日（JST）1 回まで、次をすべて満たす時間帯の初め（H:00 から `BOARD_NOTICE_WINDOW`、既定 10 分のうち）に出す。

- 11〜19 時
- その時間帯の遊びの実施中の確率が `BOARD_NOTICE_THRESHOLD`（既定 0.30。帯の最も濃い段と同じ）以上
- 前の時間帯に遊びが（20 分以上続けて）行われておらず、今も行われていない（実績）

判定は DB（`board_notices`）に 1 日 1 件記録する。通知が「なし」のときも、出すはずだったことを `fired = false` で残す。「あり」で出した通知は、`BOARD_NOTICE_SHOW`（既定 10 分）の間、応答の `notice` に入る。

#### レスポンス (HTTP 200 OK)

```json
{
  "currentTime": "15:20",
  "hours": [
    {
      "hour": 15,
      "isNow": true,
      "playLevel": 3,
      "recommended": [],
      "members": [{ "name": "enami", "avatarUrl": "https://example.com/a.png" }],
      "ongoing": [
        {
          "id": 1,
          "name": "スマブラ",
          "imageUrl": null,
          "startedAt": "14:10",
          "members": [{ "name": "hanada", "avatarUrl": "https://example.com/b.png" }]
        }
      ]
    },
    {
      "hour": 16,
      "isNow": false,
      "playLevel": 2,
      "recommended": [{ "id": 1, "name": "スマブラ", "imageUrl": null }],
      "members": [],
      "ongoing": []
    }
  ],
  "notice": { "id": "2027-01-05T15", "hour": 15, "activities": [], "members": [] }
}
```

### GET /api/board/notify

通知のあり・なし。一度も切り替えていなければ「なし」（`enabled: false`、`since: null`）。

```json
{ "enabled": true, "since": "2027-01-05T10:00:00+09:00" }
```

### PUT /api/board/notify

通知のあり・なしを切り替え、履歴に残す。`Authorization: Bearer <BOARD_NOTIFY_TOKEN>` が必要。`BOARD_NOTIFY_TOKEN` が空なら 503 で切り替えられない。

```sh
curl -X PUT http://localhost:8085/api/board/notify \
  -H "Authorization: Bearer $BOARD_NOTIFY_TOKEN" -H "Content-Type: application/json" \
  -d '{"enabled": true}'
```

### GET /api/board/notify/log

分析用。あり・なしの切り替え（古い順）と、毎日の通知の判定（日付順。`fired = false` は「なし」の期間で出すはずだったもの）。

```json
{
  "switches": [{ "id": 1, "createdAt": "2027-01-05T10:00:00+09:00", "enabled": true }],
  "notices": [{ "id": 1, "createdAt": "2027-01-05T16:00:12+09:00", "date": "2027-01-05", "hour": 16, "fired": true, "playProbability": 0.34 }]
}
```

### GET /api/schedule

選んだ曜日（月〜金）の 0〜23 時。今日の曜日なら、在室確率を今日の状況で補正する。

- `hours[].activities` は個別の活動。スコア（その時間帯の実施中の確率）の高い順に上位 N 件（`SCHEDULE_TOP_N`、既定 3）。下限（`SCHEDULE_SCORE_FLOOR`、既定 0.05）未満は出さない。
- `hours[].play`・`digital`・`analog` は、グループ「遊び」・「Switch」・「ボドゲ」。下限未満なら `null`。
- `members` は参加できそうな人（関心を登録していて、その時間帯の在室確率が 0.5 以上）。`hours[].people` はその時間帯に在室していそうな人（在室確率 0.5 以上）。

#### リクエスト

```sh
GET /api/schedule?weekday=0
```

| パラメータ | 型 | 必須 | 説明 |
| --- | --- | --- | --- |
| `weekday` | integer | いいえ | 0 = 月曜 … 4 = 金曜。省略時は、今日が平日なら今日、土日なら月曜 |

#### レスポンス (HTTP 200 OK)

```json
{
  "weekday": 0,
  "today": true,
  "currentTime": "15:04",
  "hours": [
    { "hour": 0, "people": [], "activities": [], "play": null, "digital": null, "analog": null },
    {
      "hour": 16,
      "people": [
        { "name": "enami", "avatarUrl": "https://example.com/avatar.png" }
      ],
      "activities": [
        {
          "id": 5,
          "name": "カタン(スタンダート)",
          "imageUrl": null,
          "minNumber": 3,
          "score": 0.23,
          "members": []
        }
      ],
      "play": null,
      "digital": null,
      "analog": null
    }
  ]
}
```

- `hours` は 0〜23 時の 24 件（上の例は省略している）。
- `today` は、選んだ曜日が今日の曜日なら `true`。そのときは今日の状況を反映し、過ぎた時間帯は空になる。

#### エラー

| HTTP | 条件 |
| --- | --- |
| 400 | `weekday` が 0〜4 の整数でない |

#### 使用例

```bash
curl "http://localhost:8085/api/schedule?weekday=2"
```

---

## Slack Command API

### POST /slack/command/add_event_image

Slack のスラッシュコマンド `/add_event_image` を受け取り、活動画像の登録モーダルを開く。

モーダルは対象イベントの `static_select` と、png / jpg / jpeg を1ファイル受け付ける `file_input` で構成される。
送信されると `POST /slack/interaction`（`view_submission`、`callback_id: register_event_image`）に届き、
Slack の `url_private` を Bot トークンで取得してオブジェクトストレージへ保存し、`events.image_key` を更新する。

Slack App 側に **`files:read` スコープ** と スラッシュコマンド `/add_event_image` の登録が必要。

#### リクエスト

Slack からの `application/x-www-form-urlencoded` なスラッシュコマンドペイロード。

#### レスポンス

モーダルを開いた旨のエフェメラルメッセージを返す。登録結果はモーダル送信後に `response_url` へ投稿される。

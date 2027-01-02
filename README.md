# Stay Watch Slackbot

研究室メンバーの来訪予測に基づいて、同じ話題に興味のある人が集まる時間帯をSlackで自動通知するボットです。

## 概要

Stay Watch Slackbotは、StayWatch（来訪予測システム）のAPIを利用して、研究室メンバーの来訪確率や時間を予測し、共通の話題（タグ）を持つメンバーが集まりやすい時間帯をSlackのDMで通知します。
これにより、自然な交流とコラボレーションを促進します。

## 主要機能

### 1. ユーザー管理

- SlackユーザーとStayWatch IDの紐付け
- スラッシュコマンドによる簡単なユーザー登録

### 2. イベント管理

- 「スマブラ」「Android」などの興味のある話題を登録
- 各タグに最低必要人数を設定可能
- モーダルUIによる直感的な登録

### 3. ユーザーとイベントの対応付け

- ユーザーが興味のある話題を複数選択可能
- チェックボックスUIで簡単に設定

### 4. イベントの活動履歴管理

- 各イベントごとに過去の活動履歴をデータベースに保存
- 活動履歴を基に、次回の活動予測に活用

### 5. 来訪予測・自動通知

- StayWatch APIから各ユーザーの来訪確率と時間を取得
- イベントの活動履歴から活動の発生しやすい時間帯を分析
- イベントごとに最低人数以上が集まる時間帯を自動計算
- 該当ユーザーにDMで通知
  - 例：17:35〜19:40  スマブラ

### 6. インタラクティブな確率照会

- ボットにメンションすると、ユーザー選択UIが表示
- 特定ユーザーの来訪確率をリアルタイムで確認可能

### 7. ダッシュボード（共有モニター）と通知

- 共有モニターのダッシュボード（[moment-board](https://github.com/shikasan2127/moment-board)）に表示データを返す（`GET /api/board`。毎分取られる）
  - 今の時刻から最大 4 時間ぶん（11〜19 時）の列ごとに、遊び全体の見込み（帯の段 0〜3）、おすすめの活動（最大 3 件）、遊びに参加できそうな人
  - 今の列に、今行われている活動と参加者（今日の活動ログの実績）
- 遊べそうな時間帯の初めに、ダッシュボードに通知（動画と音声）を出す。毎分判定し、1 日 1 回まで
  - 通知のあり・なしは `PUT /api/board/notify`（トークンが必要）で切り替える。「なし」の期間も、出すはずだった日時を記録する（効果の分析用）
- 予測は [stay-watch-predict](https://github.com/kajiLabTeam/stay-watch-predict) v0.3.0。詳細は [`docs/api.md`](docs/api.md) の Board API

## 技術スタック

- **言語**: Go 1.27
- **Webフレームワーク**: Gin v1.12.0
- **データベース**: MySQL 8.4
- **ORM**: GORM v1.31.1
- **Slack SDK**: slack-go/slack v0.17.3
- **インフラ**:
  - Docker / Docker Compose
  - マルチステージビルド（開発/本番環境分離）
  - 開発環境: air（ホットリロード）
  - 本番環境: Alpine Linux（軽量コンテナ）

## 前提条件

- Docker & Docker Compose
- Slack Workspace（管理者権限）
- StayWatch APIへのアクセス権

## セットアップ

### 1. リポジトリのクローン

```bash
git clone https://github.com/kajiLabTeam/stay-watch-slackbot.git
cd stay-watch-slackbot
```

### 2. 環境変数の設定

`.env`ファイルを編集して、環境変数を設定します：

```bash
# Go API
API_CONTAINER_NAME=staywatch_slackbot_go
API_PORT=8085
GIN_MODE=release

# MySQL
MYSQL_CONTAINER_NAME=staywatch_slackbot_db
MYSQL_ROOT_PASS=your_root_password
MYSQL_USER=your_user
MYSQL_PASS=your_password
MYSQL_DB=app
MYSQL_PORT=3307

# ダッシュボード（GET /api/board）と通知。値は論文用の検証で決めた既定値
BOARD_TOP_N=3                      # おすすめの活動の数
BOARD_ICON_FLOOR=0.10              # おすすめの活動に出す、実施中の確率の下限
BOARD_PLAY_LEVELS=0.10,0.20,0.30   # 帯の段の区切り（遊び全体の実施中の確率）
BOARD_NOTICE_THRESHOLD=0.30        # 通知を出す、遊び全体の実施中の確率の下限
BOARD_NOTICE_WINDOW=10m            # 時間帯の初めから、通知を判定する長さ
BOARD_NOTICE_SHOW=10m              # 通知を出してから、応答に入れておく長さ
BOARD_NOTIFY_TOKEN=                # 通知のあり・なしの切り替えに使うトークン（空なら切り替えられない）
BOARD_ABSENT_THRESHOLD=0.2         # 「もう来ない」とみなす、まだ来る確率の下限
```

`BOARD_NOTIFY_TOKEN` は `.env` にだけ書き、リポジトリやドキュメントには書かないでください。

### 3. Slack設定ファイルの作成

`src/conf/environments/slack.yml`を作成します（テンプレートをコピー）：

```bash
cd src/conf/environments
cp slack_template.yml slack.yml
```

`slack.yml`を編集して、Slack APIの認証情報を設定します：

```yaml
slack:
  signing_secret: "your_signing_secret"
  bot_user_oauth_token: "xoxb-your-bot-token"
```

#### Slack Appの設定

1. [Slack API](https://api.slack.com/apps)でアプリを作成
2. **Bot Token Scopes**に以下を追加：
   - `app_mentions:read`
   - `chat:write`
   - `commands`
   - `im:write`
   - `users:read`
3. **Event Subscriptions**を有効化し、以下を追加：
   - `app_mention`
4. **Slash Commands**を作成：
   - `/add_user` → `https://your-domain.com/slack/command/add_user`
   - `/add_tag` → `https://your-domain.com/slack/command/add_tag`
   - `/add_correspond` → `https://your-domain.com/slack/command/add_correspond`
5. **Interactivity & Shortcuts**を有効化：
   - Request URL: `https://your-domain.com/slack/interaction`

### 4. StayWatch設定ファイルの作成

`src/conf/environments/staywatch.yml`を作成します：

```bash
cp staywatch_template.yml staywatch.yml
```

`staywatch.yml`を編集して、StayWatch APIの情報を設定します：

```yaml
staywatch:
  url: "https://your-staywatch-api.com"
  users: "/api/users"
  probability: "/api/probability"
  time: "/api/time"
  api_key: "your_api_key_here"
```

### 5. MySQL設定ファイルの作成

`src/conf/environments/mysql.yml`を作成します：

```bash
cp mysql_template.yml mysql.yml
```

`mysql.yml`を編集します：

```yaml
mysql:
  user: "your_user"
  password: "your_password"
  protocol: "tcp(db:3306)"
  dbname: "app"
```

### 6. アプリケーションの起動

#### 開発環境（air でホットリロード）

```bash
# プロジェクトルートで実行
docker compose up -d
```

開発環境ではairを使用したホットリロードが有効になっており、ソースコードの変更が自動的に反映されます。

#### 本番環境（コンパイル済みバイナリ）

```bash
# 本番環境用のComposeファイルを使用
docker compose -f compose.prod.yml up -d
```

本番環境ではGoバイナリをコンパイルした軽量なAlpineベースのコンテナが起動します。
コンテナクラッシュ時やサーバー再起動時に自動的に再起動されます。

アプリケーションは `http://localhost:8085` で起動します。

## 使い方

### ユーザーの登録

Slackコマンドで自身を登録

``` sh
/add_user
```

### イベントの登録

``` sh
/add_tag
```

モーダルから各種情報を入力

- **イベント名**: スマブラ、カタン、料理会など
- **最低人数**: 集まるのに必要な最低人数（例：2）

### イベントへの参加

``` sh
/add_correspond
```

モーダルから興味のあるイベントを複数選択できます。

### 来訪確率の確認

ボットをメンション：

``` sh
@StayWatchBot
```

ユーザー選択UIが表示されるので、確認したいユーザーを選択すると、来訪確率が表示されます。

### 自動通知

`GET /notification`エンドポイントを定期的に実行することで、条件に合致したユーザーに自動でDM通知が送信されます。

送る内容は、翌日（`?weekday=0`〜`6` で曜日を指定できる。0 = 月曜）の各時間帯の成立スコアで選びます。

- 成立スコア = その時間帯に 20 分以上続けて行っている確率（stay-watch-predict v0.3.0 の活動の確率そのもの。関心者の在室による補正はしない）
- 対象は個別の活動とグループ（遊び・ボドゲ・Switch など）。ユーザごとに、関心のある活動・グループのうちスコアが最大のものを 1 つ選び、それがしきい値以上なら送る
- しきい値は環境変数 `NOTIFY_SCORE_THRESHOLD`（既定 0.5。仮の値で、検証で決め直す）
- 文面は「明日 16〜18 時にカタンができそう（一緒にできそう：tada、enami）」の 1 行。一緒にできそうな人は、本人以外の関心者で、その時間帯のどこかで在室確率が 0.5 以上の人（在室確率の高い順。在室確率は今日の状況を使わず、backend の曜日の予測から求める。いなければ括弧の部分は付けない）

Google Apps ScriptやCronジョブで定期実行を設定してください：

```bash
curl http://localhost:8085/notification
```

## API エンドポイント

| メソッド | エンドポイント | 説明 |
| --------- | -------------- | ------ |
| POST | `/slack/events` | Slackイベントの受信 |
| POST | `/slack/interaction` | Slackインタラクションの処理 |
| POST | `/slack/command/test` | テストコマンド |
| POST | `/slack/command/add_user` | ユーザー登録コマンド |
| POST | `/slack/command/add_tag` | タグ登録コマンド |
| POST | `/slack/command/add_correspond` | ユーザーとタグの対応付けコマンド |
| GET | `/notification` | 条件に合致したユーザーへのDM送信 |
| GET | `/api/board` | ダッシュボードの表示データ（帯・おすすめの活動・参加できそうな人・今の活動・通知） |
| GET | `/api/board/notify` | ダッシュボードの通知のあり・なし |
| PUT | `/api/board/notify` | 通知のあり・なしの切り替え（`Authorization: Bearer <BOARD_NOTIFY_TOKEN>`） |
| GET | `/api/board/notify/log` | 通知の記録（切り替えの履歴と毎日の判定。分析用） |
| GET | `/api/schedule` | PC・モバイルの画面の表示データ（曜日ごと） |

詳細は [`docs/api.md`](docs/api.md)。

## データベース構造

ER 図とフルスペックは [`docs/db_schema.md`](docs/db_schema.md) および [`docs/活動収集db設計.drawio`](docs/活動収集db設計.drawio) を参照。本節は概要のみ。

### Userテーブル

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| Name | string | ユーザー名 |
| SlackID | string | SlackユーザーID |
| StayWatchID | int64 | StayWatchユーザーID |
| EventUsers | []EventUser | ユーザーが参加するイベント |

### Eventテーブル

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| Name | string | イベント名（スマブラ、カタンなど） |
| Code | string | イベントを一意に定める識別子（例: 1, 0437ac48be2a81） |
| MinNumber | int | 最低必要人数（デフォルト: 2） |
| EventUsers | []EventUser | イベント参加者 |

### EventUserテーブル

Event ↔ User の中間テーブル。

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| EventID | uint | イベントID（外部キー） |
| UserID | uint | ユーザーID（外部キー） |

### Statusテーブル

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| Name | string | ステータス名（start, end, pose） |
| Logs | []Log | このステータスに関連するログ |

### Logテーブル

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| EventTime | time.Time | 活動発生時刻（JST） |
| EventID | uint | イベントID（外部キー） |
| StatusID | uint | ステータスID（外部キー） |
| RoomUsers | []User | 在室ユーザー（多対多） |
| ParticipateUsers | []User | 参加ユーザー（多対多） |

### LogsUserRoom / LogsUserParticipate テーブル

Log ↔ User の中間テーブル。`LogsUserRoom` は在室ユーザー、`LogsUserParticipate` は参加ユーザーを表す。

| カラム | 型 | 説明 |
| --------- | ----- | ------ |
| ID | uint | 主キー（gorm.Model） |
| LogID | uint | ログID（外部キー） |
| UserID | uint | ユーザーID（外部キー） |

### リレーション

- **User ↔ Event**: 多対多（`event_users` テーブルで関連付け）
- **Event ↔ Log**: 1対多（Eventは複数のLogを持つ）
- **Status ↔ Log**: 1対多（Statusは複数のLogを持つ）
- **Log ↔ User (在室)**: 多対多（`logs_user_rooms` テーブルで関連付け）
- **Log ↔ User (参加)**: 多対多（`logs_user_participates` テーブルで関連付け）

## 開発

### Docker環境について

このプロジェクトでは、開発環境と本番環境でDocker構成を分離しています。

#### 開発環境の特徴

- **ホットリロード**: airによる自動リロード機能
- **ソースマウント**: ローカルのソースコードをコンテナにマウント
- **高速な開発サイクル**: コードの変更がすぐに反映

#### 本番環境の特徴

- **軽量イメージ**: Alpine Linuxベースで最小限のサイズ
- **コンパイル済みバイナリ**: 最適化されたGoバイナリを実行
- **自動再起動**: `restart: unless-stopped`により自動復旧
- **データ永続化**: MySQLデータはDockerボリュームで永続化

### ローカル開発環境

```bash
# 依存関係のインストール
cd src
go mod download

# アプリケーションの実行（ローカル）
go run main.go
```

### ログの確認

```bash
# 開発環境
docker compose logs -f api

# 本番環境
docker compose -f compose.prod.yml logs -f api
```

または

```bash
tail -f log/server.log
```

### データベースへの接続

```bash
docker exec -it staywatch_slackbot_db mysql -u kjlb -p app
```

### データベースの永続化

MySQLのデータは名前付きボリューム `mysql_data` に永続化されます。
コンテナを削除しても、データは保持されます。

```bash
# ボリュームの確認
docker volume ls | grep mysql_data

# ボリュームの削除（データも削除されるので注意）
docker volume rm stay-watch-slackbot_mysql_data
```

### コンテナの停止

```bash
# 開発環境
docker compose down

# 本番環境
docker compose -f compose.prod.yml down
```

### コンテナの再ビルド

```bash
# 開発環境
docker compose up -d --build

# 本番環境
docker compose -f compose.prod.yml up -d --build
```

## プロジェクト構造

``` sh
stay-watch-slackbot/
├── compose.yml              # Docker Compose設定（開発環境）
├── compose.prod.yml         # Docker Compose設定（本番環境）
├── .env                     # 環境変数
├── docker/                  # Dockerファイル
│   ├── app/
│   │   └── dockerfile       # マルチステージビルド対応
│   └── db/
│       └── my.cnf           # MySQL設定
├── log/                     # ログファイル
│   └── server.log
└── src/                     # ソースコード
    ├── main.go              # エントリーポイント
    ├── go.mod               # Go依存関係管理
    ├── go.sum
    ├── .air.toml            # air設定（開発環境用）
    ├── conf/                # 設定管理
    │   ├── config.go
    │   └── environments/    # 環境別設定ファイル
    │       ├── slack.yml
    │       ├── staywatch.yml
    │       └── mysql.yml
    ├── controller/          # HTTPハンドラー
    │   ├── init.go
    │   ├── helper.go
    │   ├── slack_event.go
    │   ├── slack_interaction.go
    │   ├── slack_command.go
    │   ├── slack_dm.go
    │   └── GAS_event.go
    ├── service/             # ビジネスロジック
    │   ├── init.go
    │   ├── slack_event.go
    │   ├── user.go
    │   ├── event.go
    │   ├── event_user.go
    │   ├── log.go
    │   ├── status.go
    │   ├── staywatch.go
    │   ├── activity.go      # 活動履歴管理
    │   ├── notification.go  # 通知処理
    │   └── occupancy.go     # 在室状況管理
    ├── model/               # データモデル
    │   ├── struct.go        # 全モデル定義
    │   ├── user.go
    │   ├── event.go
    │   ├── event_user.go
    │   ├── log.go
    │   └── status.go
    ├── prediction/          # 予測アルゴリズム
    │   ├── clustering.go    # クラスタリング
    │   └── probability.go   # 確率計算
    ├── lib/                 # ユーティリティ
    │   ├── sql.go
    │   ├── http_client.go
    │   ├── staywatch_client.go
    │   ├── math_utils.go
    │   └── time_utils.go
    └── router/              # ルーティング
        └── router.go
```

## トラブルシューティング

### ポート競合エラー

別のアプリケーションがポート3307または8085を使用している場合、`.env`ファイルでポート番号を変更してください。

### Slack認証エラー

`slack.yml`のトークンと署名シークレットが正しいか確認してください。

### データベース接続エラー

- `mysql.yml`の設定が`.env`の設定と一致しているか確認
- MySQLコンテナが起動しているか確認: `docker compose ps`

### コンテナが自動再起動しない（本番環境）

本番環境で `restart: unless-stopped` が設定されているか確認してください。
手動で `docker compose stop` した場合は再起動しません。

### データベースのデータが消える

Docker Composeの設定でボリューム定義が正しいか確認してください。
`docker volume ls` でボリュームが作成されているか確認できます。

## ライセンス

このプロジェクトは梶研究室チームによって開発されています。

## コントリビューション

プルリクエストを歓迎します。大きな変更の場合は、まずissueを開いて変更内容を議論してください。

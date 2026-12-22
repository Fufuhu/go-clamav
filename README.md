# go-clamav

go-clamavは、ClamAVを使用してS3バケットにアップロードされたファイルをスキャンするためのソフトウェアです。


## 構成

### 全体構成

S3バケットにファイルがアップロードされると、S3イベント通知がSQSに送信されます。go-clamavはSQSからメッセージを受信し、 ファイルをスキャンします。
スキャン結果はDynamoDBに保存されます。

スキャン結果(`Status`)は以下のいずれかです。

| Status | 内容 |
| --- | --- |
| `clean` | 検査した結果、何も検出されなかった |
| `infected` | ウイルスが検出された |
| `unscanned` | ファイルサイズなどがClamAVの上限を超えたため、検査しきれなかった |

clamdの停止などで検査の結果が得られなかった場合は、スキャン結果を保存せず、SQSのメッセージの再配信に任せます。

ClamAVが参照するシグネチャデータベースは、サイドカーコンテナとして起動しているfreshclamコンテナとボリュームを共有することで、定期的に更新されます。


### ローカルでの開発

compose.yamlにある通り、以下のコンテナ構成で開発ができるようになっています。

1. SeaweedFS
    + Apache License 2.0で公開されている、S3互換のAPIを持つ分散ストレージです
    + [seaweedfs/seaweedfs](https://github.com/seaweedfs/seaweedfs)にてコードは公開されています
    + S3 APIの認証情報は`seaweedfs/s3.json`で設定しています
2. ElasticMQ
    + [SoftwareMill社](https://softwaremill.com/)が開発するAmazon SQS互換のインタフェースを持つインメモリメッセージキューソフトウェアです
    + [softwaremill/elasticmq](https://github.com/softwaremill/elasticmq)にてコードは公開されています。
3. DynamoDB Local + DynamoDB Admin
    + DynamoDB Localは、Amazon Web Serviceが提供するDynamoDBを使ったアプリケーションの開発とテストをローカルで進められるようにするためのツールです。
    + 詳細については、[公式ドキュメント](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.html)を参照してください。

compose.yamlに記載されているほかコンテナは、上記コンテナの初期設定を行うためのサイドカーコンテナです。

### ローカルでの起動手順

docker composeでgo-clamavの動作に必要な関連コンテナが一通り起動します。

```bash
$ docker compose up -d
```

起動タイミング次第では、DynamoDBのテーブルなどが作成されていない場合があります。
その場合は上記コマンドを再度実行してください。

### 環境変数

go-clamavを動かすためには、`config/config.go`に記載されている環境変数を設定する必要があります。

+ QUEUE_URL
  + SQSキューのURL、ローカル開発の場合は、ElasticMQのキューURLを指定します。
  + compose.yamlを利用しているの場合は、`http://localhost:9324/000000000000/queue1` を指定します。
+ REGION
  + 各種リソースが配置されているリージョンを指定します。
  + デフォルトでは、東京リージョン(`ap-northeast-1`)を指定します。
+ MAX_NUMBER_OF_MESSAGES
  + 1回のリクエストで取得するSQSキュー内メッセージの最大数を指定します。
  + デフォルトでは1となっています。
+ VISIBILITY_TIMEOUT
  + SQSキュー内のメッセージの可視性タイムアウトを指定します。
  + デフォルトでは30秒となっています。
  + 非常に大きなファイルをスキャンする場合は、この値を大きくすることを検討してください。
+ WAIT_TIME_SECONDS
  + ロングポーリングを行う際の待機時間を指定します。
  + デフォルトでは20秒となっています。
+ BASE_URL
  + SQSキューにアクセスする際のエンドポイントを指定します。
  + ローカル開発の際に、ElasticMQのエンドポイントを指定するための環境変数です。
  + compose.yamlを利用しているの場合は、`http://localhost:9324` を指定します。
+ DYNAMODB_TABLE_NAME
  + スキャン結果を保存するDynamoDBテーブル名を指定します。
  + デフォルトでは、`ScanResults` となっています。 
+ DYNAMODB_TABLE_INFECTED
  + ウイルス検出されたファイルと、検査しきれなかったファイルの情報を保存するDynamoDBテーブル名を指定します。
  + デフォルトでは、`InfectedScanResults` となっています。
+ DYNAMODB_BASE_URL
  + DynamoDBにアクセスする際のエンドポイントを指定します。
  + ローカル開発の際に、DynamoDB Localのエンドポイントを指定するための環境変数です。
  + compose.yamlを利用しているの場合は、`http://localhost:8000` を指定します。
+ CLAMD_HOST
  + ClamAVのホスト名を指定します。
  + デフォルトでは`localhost`となっています。compose.yamlを利用している場合の指定もデフォルトままで問題ありません。
  + 本番環境では、ClamAVが稼働しているホスト名を指定してください。ECSで単一のタスク定義の中でClamAVとgo-clamavを動かす場合は、`localhost`を指定してください。
+ CLAMD_PORT
  + ClamAVのポート番号を指定します。
  + デフォルトでは`3310`となっています。compose.yamlを利用している場合の指定もデフォルトままで問題ありません。
+ SCANNING_TARGET_FILE_PATTERNS
  + スキャンするファイル名のパターンをgoの正規表現で指定します。正規表現に一致しない名前のファイルはスキャンをスキップします。
  + 複数指定する場合は、カンマ区切りで指定します。（ex, `"pattern1\..*,pattern2-.*\.pdf"`）
  + 何も指定しない場合は、すべてのファイルをスキャンします。


ほか`config/config.go`に記載されていない環境変数としては以下が必要です。

+ AWS_ACCESS_KEY_ID
  + AWSのアクセスキーを指定します。
  + compose.yamlを使っている場合は、`localaccesskey` を指定します。
+ AWS_SECRET_ACCESS_KEY
  + AWSのシークレットアクセスキーを指定します。 
  + compose.yamlを使っている場合は、`localsecretkey` を指定します。

なお、`AWS_ACCESS_KEY_ID`および`AWS_SECRET_ACCESS_KEY`は、compose.yaml利用時には、SeaweedFSのS3 API(`http://localhost:8333`)にアクセスする際の認証情報となります（`seaweedfs/s3.json`で定義）。

### ローカルでの各種UIへのアクセス
ブラウザで以下のURLにアクセスすることで、各種UIにアクセスできます。
- SeaweedFS Filer: `http://localhost:8888`（`/buckets/test/` 配下でtestバケットの中身を確認できます）
- ElasticMQ: `http://localhost:9325`
- DynamoDB Admin: `http://localhost:8001`

### ローカルでのメインプロセスの起動
上記のdocker composeでgo-clamavの動作に必要な関連コンテナを起動した状態で、以下のコマンドを実行します。
メインプロセスを起動した状態で、事項のキュー操作を行うとスキャンが実行されます。

```bash
# ビルド
# goenvなどでgo.mod記載のバージョンに合わせてください
$ go build

# 実行
$ ./exec_local.sh
```

## compose.yaml利用時のキューの操作

あらかじめSeaweedFSのtestバケットにファイルをアップロードしておくと、go-clamavの動作確認が可能です。
なお、SeaweedFSへのファイルアップロードイベントのElasticMQへの通知設定ができていないため、AWS CLIを使ってSQSにメッセージを送信する必要があります。

以降で上げているコマンドを正しく実行するためにはSeaweedFSのtestバケットに以下のファイルをアップロードする必要があります。
testバケットは`docker compose up -d`時に`seaweedfs-init`コンテナが作成します。

1. eicar.txt
    + [EICARテストファイル](https://ja.wikipedia.org/wiki/EICAR%E3%83%86%E3%82%B9%E3%83%88%E3%83%95%E3%82%A1%E3%82%A4%E3%83%AB)です。
    + ウイルススキャンの動作確認でウイルス感染時の挙動をエミュレートする際に利用します。
2. test.txt
    + 正常なテキストファイルです。中身は何でも構いません。

AWS CLIを使う場合は、以下のようにアップロードできます。

```bash
$ export AWS_ACCESS_KEY_ID=localaccesskey AWS_SECRET_ACCESS_KEY=localsecretkey AWS_DEFAULT_REGION=ap-northeast-1
$ aws --endpoint-url http://localhost:8333 s3 cp eicar.txt s3://test/eicar.txt
$ aws --endpoint-url http://localhost:8333 s3 cp test.txt s3://test/test.txt
```

以降は、ElasticMQを使ってキューを操作するためのコマンドを記載しています。

<details>
  <summary>eicar.txtのアップロードイベントテスト用コマンド</summary>


```
aws sqs send-message --queue-url http://localhost:9324/000000000000/queue1 \
 --endpoint-url http://localhost:9324 \
 --message-body '{"Records": [{
      "eventVersion": "2.1",
      "eventSource": "aws:s3",
      "awsRegion": "ap-northeast-1",
      "eventTime": "2022-08-07T14:33:59.870Z",
      "eventName": "ObjectCreated:Put",
      "userIdentity": {
        "principalId": "AWS:AIDAVMRY2N7OKTN33RYNV"
      },
      "requestParameters": {
        "sourceIPAddress": "60.95.0.122"
      },
      "responseElements": {
        "x-amz-request-id": "Q73VJ1CPJ64CKJQ0",
        "x-amz-id-2": "jqP4VGy4ubSEOvB+XRCdTjWUJEuCkkWRyiRlxdKCNqjP8cTjRUg0JGhDYsW9RprSsQPqdnlOviWD11mpmynwSJzlRyzzT8rgCka5XEnLzq8="
      },
      "s3": {
        "s3SchemaVersion": "1.0",
        "configurationId": "SQS-Event",
        "bucket": {
          "name": "test",
          "ownerIdentity": {
            "principalId": "A2B5KBXGR14B9R"
          },
          "arn": "arn:aws:s3:::20220807-sqs-test"
        },
        "object": {
          "key": "eicar.txt",
          "size": 9846,
          "eTag": "ad1cdeed43375dca5b5e892be0968525",
          "sequencer": "0062EFCD57CFFC5419"
        }
      }
    }]}'
```
</details>

<details>
    <summary>test.txtファイルのアップロードイベントテスト用コマンド</summary>

```
aws sqs send-message --queue-url http://localhost:9324/000000000000/queue1 \
 --endpoint-url http://localhost:9324 \
 --message-body '{"Records": [{
      "eventVersion": "2.1",
      "eventSource": "aws:s3",
      "awsRegion": "ap-northeast-1",
      "eventTime": "2022-08-07T14:33:59.870Z",
      "eventName": "ObjectCreated:Put",
      "userIdentity": {
        "principalId": "AWS:AIDAVMRY2N7OKTN33RYNV"
      },
      "requestParameters": {
        "sourceIPAddress": "60.95.0.122"
      },
      "responseElements": {
        "x-amz-request-id": "Q73VJ1CPJ64CKJQ0",
        "x-amz-id-2": "jqP4VGy4ubSEOvB+XRCdTjWUJEuCkkWRyiRlxdKCNqjP8cTjRUg0JGhDYsW9RprSsQPqdnlOviWD11mpmynwSJzlRyzzT8rgCka5XEnLzq8="
      },
      "s3": {
        "s3SchemaVersion": "1.0",
        "configurationId": "SQS-Event",
        "bucket": {
          "name": "test",
          "ownerIdentity": {
            "principalId": "A2B5KBXGR14B9R"
          },
          "arn": "arn:aws:s3:::test"
        },
        "object": {
          "key": "test.txt",
          "size": 9846,
          "eTag": "ad1cdeed43375dca5b5e892be0968525",
          "sequencer": "0062EFCD57CFFC5419"
        }
      }
    }]}'
```

</details>


<details>
    <summary>キューのメッセージをすべてパージするコマンド</summary>

```
aws sqs purge-queue \
    --queue-url http://localhost:9324/000000000000/queue1 \
    --endpoint-url http://localhost:9324
```
</details>
# テスト観点一覧

go-polipo のテストで確かめるべき観点と、それぞれを今どのテストが確かめているかの一覧です。テスト設計が担当者によってばらつかないようにするためのものです。観点は想像力ではなく決まった出どころから拾っているので、二人が別々にこの一覧をたどっても、同じものが見つかります。

## 使い方

- **動作を追加・変更するとき**:関係する観点を探し、そこに挙げた値の分類がどれもテストされているか確かめて、新しいテストの名前を行に書き足します。新しい設定、ヘッダー、ステータス、エラーメッセージには、行を追加します。
- **バグを直すとき**:見落としていたケースを該当する行に足します。該当する行がなければ一覧に抜けがあったということなので、行を追加します。
- **レビューするとき**:変更が関係する行をたどります。特に「抜け」の列を見ます。

各行には、試すべき**値の分類**(同値分割と、その中の境界値)、それを確かめている**テスト**(テスト関数名。`TestScenario*` は `scenario_test.go` と `scenario_parent_test.go` の手順付きシナリオ)、わかっている**抜け**を書いています。「確かめている」とは、名前が出てくるだけでなく、テストがその動作を検査しているという意味です。

## 観点の出どころ

| 出どころ | そこから拾うもの |
|---|---|
| RFC 9110 / 9111 / 9112 | プロキシとキャッシュとして go-polipo に関係する、すべての MUST と SHOULD |
| `config.sample`、`config.go` | 各設定の既定値、変更した値、不正な値 |
| `docs/PARITY_AUDIT.md` | 各行で、v1.1.x から引き継いだ動作、または選んだ違い |
| `CHANGES` | 直したバグごとに、見落としていたケース |
| エラー応答とログメッセージ | 失敗の道すじごとに、それを起こすもの |
| ISO/IEC 25010 の品質特性 | 機能以外の観点(9節) |

## 1. クライアントとアクセス制御

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| C1 | クライアントのアドレスと `allowedClients` | 既定(ループバック)、列挙した IP、CIDR、含まれない、不正な指定 | TestProxyAllowedClients, TestProxyAllowedClientsCIDR, TestProxyAllowAll | |
| C2 | `authCredentials` | 未設定、正しい、誤り、ヘッダーの形式が不正、転送/CONNECT/ローカルページそれぞれ | TestProxyAuthCredentials, TestProxyAuthCredentialsUnsetByDefault, TestScenarioRestrictedProxy | |
| C3 | オープンプロキシの警告 | ループバック以外で待ち受け、認証あり/なし | TestIsOpenProxy, TestWarnIfOpenProxy | |
| C4 | クライアントが去る | 空き待ちの間、本文の途中 | TestSemaphoreWaitEndsWhenClientLeaves, TestStoreDiscardsIncompleteBody | |
| C5 | 遅いクライアント | ヘッダーが `clientTimeout` より遅い、keep-alive で待機 | TestClientTimeout | |
| C6 | 同時実行 | `maxConcurrentRequests` 未満/ちょうど、0(無制限)、CONNECT は対象外 | TestSemaphoreWaitEndsWhenClientLeaves, semaphore_test.go | |

## 2. リクエスト

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| R1 | メソッド | GET、HEAD、POST/PUT/DELETE(安全でない)、OPTIONS、TRACE、CONNECT | TestProxyHandleForward, TestUnsafeRequestInvalidatesCache, TestMaxForwards, TestRangeIgnoredForHead | |
| R2 | リクエストターゲットの形式 | absolute、パスのない absolute(`OPTIONS` は `*` で転送。親経由は除く)、origin(ローカルページ)、authority(CONNECT)、asterisk(`OPTIONS *`) | TestProxyLocalInterface, TestProxyOtherLocalFormIsNotFound, TestProxyConnectTunnel, TestOptionsWithEmptyPath, TestOptionsWithEmptyPathThroughParent, TestOptionsAsteriskToProxy | |
| R3 | 接続先のポート | `allowedPorts` の内/外、`tunnelAllowedPorts` の内/外、不正 | TestProxyForwardPortNotAllowed, TestProxyHandleConnectInvalidPort, TestDefaultAllowedPorts, TestDefaultTunnelAllowedPorts, TestScenarioRestrictedProxy | |
| R4 | 接続先のアドレス | 公開、ループバック、リンクローカル、プライベート、それらが混ざって解決される名前 | TestAddressClasses, TestCheckDestination, TestForbidLocalDestinationsForward, TestForbidLocalDestinationsConnect | |
| R5 | forbidden 系の一覧 | ドメイン、サブドメイン、正規表現、ファイルを並べたディレクトリ、再読み込み、末尾に `.` の付いたホスト(ドメイン、正規表現、ポート付き、CONNECT)。ブロックした要求(`forbiddenUrl` の有無、GET・HEAD・POST、CONNECT は 403 のまま)、`forbiddenUrl` と `forbiddenRedirectCode` の受け付ける値・拒む値、`forbiddenUrl` 自体が一覧に載っている(ドメイン、正規表現、その URL への要求。起動時と再読み込み時の警告) | TestForbiddenMatch, TestForbiddenMatchTunnel, TestForbiddenLoadDirectory, TestProxyForbiddenFiltering, TestProxyForbiddenTunnelsFile, TestProxyReload, TestForbiddenMatchTrailingDot, TestForbiddenRedirectSettings, TestForbiddenRedirect, TestForbiddenURLBlockedWarning | |
| R6 | リクエストの Cache-Control | なし、no-cache、no-store、max-age(0/n/不正)、max-stale(なし/値なし/n/不正)、min-fresh、only-if-cached、複数行 | TestRequestCacheControlBoundsFreshness, TestLookupReadsEveryRequestCacheControlLine, TestStoreSkipsRequestNoStore, TestOnlyIfCached, TestReloadRevalidatesFreshEntry | |
| R7 | Pragma | Cache-Control の有無と `no-cache` | TestPragmaNoCache | |
| R8 | クライアント自身の条件付きヘッダー | If-None-Match(一致、不一致、弱い ETag、複数、`*`、ETag の中のカンマ、書式の誤り)、If-Modified-Since(Last-Modified より後・同じ・前、Last-Modified が無ければ Date、無効な値)、両方(If-None-Match で決まる)、GET・HEAD・POST、Range との組み合わせ。キャッシュが新鮮(キャッシュから 304)、relaxTransparency・proxyOffline・オリジンの失敗で古いものを返す、検証子を持つ古いキャッシュ(キャッシュの検証子で再検証し、304 か保存済みの 200。キャッシュは更新)、古くて変わっていた(新しい 200)、キャッシュ無し・検証子無し・Vary 付き・要求の no-cache(そのまま転送)。304 のヘッダ。If-Match と If-Unmodified-Since は判定しない | TestETagListMatches, TestClientValidatorsNotModified, TestConditionalRequestAnsweredFromCache, TestConditionalStaleFallback, TestConditionalOffline, TestClientConditionalOnStaleEntry, TestClientConditionalRevalidatesStoredEntry, TestClientConditionalPassedOn, TestClientConditionalStaleEntryChanged, TestClient304PassesThroughWithoutCachedEntry | |
| R9 | Range | 単一、終端なし、末尾指定、複数、満たせない、不正、If-Range の一致/不一致、応えたあとキャッシュの本文がきちんと閉じられること、ディスクの項目を範囲だけ読む場合(Content-Length あり)と全部読む場合(chunked、大きさの不一致) | TestParseByteRange, TestWriteRangeKeepsOriginalCloser, TestRangeServedFromDisk, TestRangeServedFromCache, TestRangeUnsatisfiableFromCache, TestRangeIgnoredWhenNotApplicable, TestRangeIfRangeMatchServesPartial, TestRangeIfRangeMismatchServesWhole | |
| R10 | ホップバイホップと転送系のヘッダー | エンドツーエンドのヘッダーを指す Connection、X-Forwarded-*、Forwarded、`censoredHeaders`、Referer(`censorReferer`) | TestForwardedRequestHeaders, TestConditionalHeadersSurviveConnection, TestCensoredHeadersStrippedFromRequest, TestCensorReferer* | |
| R11 | Via、Max-Forwards | Via のループ、`disableVia`、Max-Forwards 0/n/不正 | TestVia, TestViaLoopDetected, TestMaxForwards | |
| R12 | 認証付きリクエスト | Authorization あり | TestStoreSkipsAuthenticated | |
| R13 | Expect | 本文付きリクエストの 100-continue、go-polipo が拒否するリクエストの 100-continue、知らない指定(417)。最終応答の前に 1xx が2つ以上来ても受け入れる(RFC 9110 15.2 節。net/http が 100 Continue を2回送ることがある) | TestScenarioExpectContinue | |

## 3. オリジンの応答

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| O1 | ステータス | 200、206、304、3xx、4xx、5xx、407(親プロキシの有無) | TestCacheInvalidAndNonGetCases, TestConditionalRevalidation304ServesCachedBodyAndRefreshes, TestParentProxyRefusesCredentials | |
| O2 | 応答の Cache-Control | max-age、s-maxage、no-store、no-cache、private、must-revalidate、proxy-revalidate、複数行 | TestFreshnessLifetime, TestStoreReadsEveryCacheControlLine, TestStoreCachesNoCacheButAlwaysStale, TestStaleForbiddenEntryNotServedStale | |
| O3 | Cache-Control がないときの鮮度 | Expires、Last-Modified からの推定、どちらもない、Date がない | TestHeuristicFreshnessLifetime, TestFreshnessLifetime, TestMissingDateIsAppended | |
| O4 | 検証子 | 強い/弱い ETag、Last-Modified、なし | TestConditionalRevalidationSendsIfModifiedSince, TestNoConditionalHeadersWithoutValidators | |
| O5 | Vary | なし、ETag 付きの Vary、ETag なしの Vary、`dontTrustVaryETag` | TestStoreCachesVaryButAlwaysStale, TestAddConditionalHeadersVary*, TestAddConditionalHeadersDontTrustVaryETagTrue | |
| O6 | Set-Cookie | あり、`dontCacheCookies` | TestStoreSkipsSetCookie | |
| O7 | 本文の長さ | Content-Length、chunked、切断で終わる、`maxDiskCacheEntrySize`/`memoryCacheMaxEntrySize` 超え、途中で上限を超える | TestStoreSkipsOversizedEntries, TestStoreDropsBodyThatGrowsPastLimit, TestMemoryCacheMaxEntrySize | |
| O8 | Content-Encoding | オリジンからの gzip、勝手に圧縮しない | TestNoTransparentCompression | |

## 4. オリジンとネットワークの状態

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| N1 | オリジンに届くか | 正常、拒否、ホスト名がない、タイムアウト(`serverTimeout`)、本文の途中で止まる、本文の途中で切れる | TestProxyForwardRoundTripError, TestUpstreamErrorReply, TestServerTimeoutAwaitingHeaders, TestServerTimeoutMidBody, TestStoreDiscardsIncompleteBody | |
| N2 | 接続の再利用 | `serverIdleTimeout` 内なら再利用、過ぎたら閉じる | TestServerTimeoutOnReusedConnection, TestServerIdleTimeout | |
| N3 | エラー応答の本文 | ネットワークの情報を漏らさない | TestUpstreamErrorBodyRevealsNothing | |

## 5. キャッシュの状態

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| S1 | エントリ | なし、メモリの新鮮なヒット、ディスクの新鮮なヒット、古い、古いが古いまま返せない、Vary/no-cache のエントリ | TestCacheStoreAndLookup, TestDiskHitPromotedToMemory, TestMemoryCacheRespectsFreshnessAndVary, TestVaryEntryNeverServedWithoutRevalidation, TestScenarioCacheLifecycle | |
| S2 | 再検証 | 304 でヘッダーを合成、200 で置き換え、エントリなしの 304 | TestConditionalRevalidation200ReplacesCache, TestRevalidation304UpdatesStoredHeaders, TestRevalidation304WithoutCachedEntryIsAnError | |
| S3 | 階層 | ディスクなし、メモリなし、両方なし、追い出し | TestDiskCacheDisabled, TestMemoryCacheDisabled, TestMemoryCacheEntriesEviction, TestMemoryCacheIndependentOfNoDiskCache | |
| S4 | ディスク上のファイル | 壊れている、一時ファイル(書き込み中/放置)、`diskCacheUnlinkTime` を過ぎて未使用、保存は古いが最近使った(ディスクから/メモリから。1時間以内は書き換えない)、大きくて未使用(`diskCacheTruncate*`)、HTTP の鮮度では古いが最近使った:残す(ETag あり/Last-Modified あり/validator なし) | TestExpire, TestExpireTemporaryFiles, TestExpireRemovesLargeStaleEntries, TestCacheHitRefreshesAccess, TestExpireKeepsStaleEntries | |
| S5 | ディスクのエラー | キャッシュディレクトリに書けない、エントリが読めない、ディスクがいっぱい | TestScenarioDiskErrors | ディスクがいっぱい(テストで起こす移植性のある方法がない) |
| S6 | 無効化 | 安全でないメソッドがその URL を無効にする | TestUnsafeRequestInvalidatesCache | |
| S7 | 同じ URL への同時の要求(collapsed forwarding) | まとめてよい要求(GET。HEAD・POST・Authorization・Range・no-cache・no-store・Pragma は除く)、小さく新鮮な応答(後続は待ってキャッシュから答えられる。条件付きの後続も。オリジンへは1回)、ヘッダの時点で放す(private、no-store、Set-Cookie、Vary、no-cache、寿命なし、長さ不明、memoryCacheMaxEntrySize 超え、200 以外)、後続の切断、先頭の失敗、再検証の共有、Range の要求は待たない、先頭のクライアントの切断(取得は中止され、後続はそれぞれ取得する) | TestCanCollapse, TestCollapsedForwarding* | |
| S8 | ディスクキャッシュの総量(`diskCacheMaxSize`) | 設定(既定 -1、バイト数、無効な値)、1件あたりの実際の上限。起動時に数えた総量が、保存・置き換え・無効化・掃除のあとも合っていること。削りは使われていない順に 90% まで消し、その間に使われたエントリは残す。上限を超える保存で削りが始まる。上限より大きい1件は保存しない(長さ宣言あり・chunked)。`-x` も削る(`RemovedForLimit`)。状態表示(集計中、総量と上限、off) | TestEffectiveMaxDiskEntrySize, TestDiskCacheMaxSizeSetting, TestDiskSizeAccounting, TestTrimDisk*, TestStoreTriggersTrim, TestStoreRefusesEntryOverLimit, TestExpireTrimsToLimit, TestStatusPageDiskSize, TestFormatSize | Windows では読み込み中のファイルを消せず、次の削りに回す(テストしていない) |

## 6. デシジョンテーブル

まとめて確かめる価値のある組み合わせです。各マスが1つのテストケースです。

**オリジンに届かないとき(`relaxTransparency` × エントリ)**

| エントリ | false | maybe | true |
|---|---|---|---|
| 新鮮 | 返す(接続しない) | 返す | 返す |
| 古い、古いまま返せる | 502 | 古いもの + Warning 111 | 古いもの + Warning 110、接続しない |
| 古い、must-revalidate | 502 | 502 | 502 |
| なし | 502 | 502 | 502 |

テスト:TestRelaxTransparency*, TestStaleForbiddenEntryNotServedStale, TestScenarioCacheLifecycle。

**`proxyOffline`(× エントリ)**:新鮮 → 返す、古いまま返せる → Warning 112、must-revalidate → 504、なし → 502。テスト:TestProxyOffline*, TestScenarioOffline。

**保存するか(メソッド × ステータス × リクエスト/応答の指示 × 認証 × Cookie × サイズ)**:TestCacheInvalidAndNonGetCases, TestStoreSkips*。

## 7. 上流への経路

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| U1 | 直接 | HTTP、CONNECT | TestProxyHandleForward, TestProxyConnectTunnel, TestScenarioHTTPS | |
| U2 | HTTP の親プロキシ | 転送、CONNECT、認証情報が正しい/誤り/URL に記載、親が拒否、`https://` の親(証明書を信頼する/しない)、大文字のスキーム | TestNormalizeProxyURL, TestParentProxyAuthCredentials, TestParentProxyRefusesCredentials, TestConnectThroughParentProxy*, TestScenarioHTTPParentProxy, TestScenarioHTTPSParentProxy | |
| U3 | SOCKS5 の親プロキシ | 転送、CONNECT、認証情報が正しい/誤り | TestDialContextSocks, TestSocksAuthCredentials, TestScenarioSocksParentProxy | |
| U4 | SOCKS 経由の HTTP 親プロキシ | 両方を設定:転送も CONNECT も SOCKS サーバー経由で親に届く | TestScenarioHTTPParentThroughSocks | |
| U5 | トンネルの寿命 | 通信中、`tunnelIdleTimeout` を超えて無通信、片側だけ閉じる(`tunnelIdleTimeout` の有無それぞれ) | TestTunnelIdleTimeout*, TestTunnelOutlivesTimeouts, TestConnectForwardsBytesSentWithTheRequest, TestTunnelHalfClose | |

## 8. 運用

| # | 観点 | 値の分類 | テスト | 抜け |
|---|---|---|---|---|
| P1 | 起動 | 設定ファイルなし、正しい、不正な行、知らない変数、コマンドラインの `var=val` | TestRunBadConfigFile, TestRunBadCommandLineVar, TestLoadConfig, TestParseLine* | |
| P2 | 値の書き方 | 型ごと:bool、int(16進/8進)、時間(桁あふれを含む)、大きさ(カンマ、SI と IEC の単位、-1、k/m/g だけ、小数、カンマの位置の誤り、桁あふれ。カンマ区切りの表示と読み戻し、設定ページ)、件数(カンマ、符号、カンマの位置の誤り。カンマ区切りの表示、ポート番号・コード・ビットマスクは区切らない)、`-v` の表示がすべて読み戻せる、tristate、ポートの集合、リスト、引用符付き | TestSetAllKeys, TestParseLevelFormats, TestParseDuration, TestParseSize, TestGroupDigits, TestParseCount, TestConfigChangeSize, TestParsePortSet, TestRelaxTransparencyTristate | |
| P3 | コマンド | `-h`、`-v`(Polipo と同じく名前順、時間は `32d` の形。バージョンとビルドしたコミット:変更なし、modified、ローカル時刻とタイムゾーン名(名前の無いゾーンはオフセット)、時刻が無い・誤り、リビジョンが無い、ビルド情報が無い)、`-x` | TestRunHelp, TestRunVersion, TestFormatBuildVersion, TestEntriesSortedByName, TestFormatDuration, TestRunExpire, TestRunExpireMissingRoot | |
| P4 | ローカルページ | トップ、config、status、flush、reload、トップ・config・status のバージョンとビルドしたコミット、メソッド、よその Host、クロスサイトの POST、`disableLocalInterface` | TestProxyLocalInterface, TestStatusPage, TestProxyFlushEndpoint, TestProxyReloadEndpoint, TestLocalInterfaceRefuses*, TestScenarioLocalPages, TestBuildVersionShown | |
| P9 | `localDocumentRoot` の下のファイル | 未設定(404)、拡張子ごとのファイル(`.pac`、`.html`、`.js`、知らない拡張子、大文字)、`index.html` のあるディレクトリ・無いディレクトリ、末尾の `/` なしのディレクトリ(301。よそのサイトへは向けない)、無いファイル、`..` や symlink でルートの外へ出る・ルートの中の symlink、GET・HEAD・ほかのメソッド(405)、`disableLocalInterface` の有無と `/polipo/`、`authCredentials`(`.pac` の GET・HEAD は不要、ほかのファイルとメソッドは必要)、よその Host、許可されていないクライアント、If-Modified-Since、Range | TestLocalDocumentRootSetting, TestLocalDocumentServed, TestLocalDocumentStaysInRoot, TestLocalDocumentAccess, TestLocalDocumentConditional | |
| P10 | ディスクキャッシュの一覧(`/polipo/index`、`/polipo/recursive-index`) | `disableIndexing` が true(403、トップページにリンクなし)・false、前方部分が空・短い・ホスト・パス・ホスト名の途中、plain(深いエントリはディレクトリの行に)と recursive、URL 順、上限を超える件数、大きさ・日付・最後に使った日時・fresh/stale、ページの中の URL のエスケープ、URL とディレクトリの一覧へのリンク、ディスクキャッシュが無効、空のキャッシュ、`disableLocalInterface` | TestDisableIndexingSetting, TestIndexDiskEntries, TestIndexPage, TestIndexDisabledOrNoCache | |
| P11 | `/polipo/config` からの変数の変更 | `disableConfiguration` が true(入力欄なし、POST は 403)・false、入力欄は `runtimeSettableKeys` だけ・真偽値と3値は選択肢、正しい変更(変えられる種類ごと、キャッシュ側にも見える、古いコピーは変わらない、ページに出る)、変えられない変数・ファイルの場所・知らない名前・種類ごとの不正な値(何も変わらない)、他サイトからの POST、次の要求からすぐ効く、要求を処理している最中の変更(レース検出器) | TestDisableConfigurationSetting, TestConfigPageForm, TestConfigChange, TestConfigChangeRefused, TestConfigChangeTakesEffect, TestConfigChangeConcurrent | |
| P12 | URL を1件キャッシュから消す(`/polipo/remove`) | メモリとディスクから消える、ディスクの総量が減る、ほかのエントリは残る、元の一覧のページへ戻る、`return` が一覧のページでない(別のパス、`//host`、絶対 URL、`..`)なら `/polipo/` へ、もう一度消す・キャッシュに無い URL(303、何もしない)、`Invalidate` が消したかどうかを返す(メモリだけ、ディスクだけ)、GET(405)、ほかのサイトからの POST(403)、`disableIndexing` か `disableConfiguration` が true(403、エントリは残る、ボタンは出ない)、空・相対・`https://`・ホスト無し・解析できない URL(400)、Remove ボタンはエントリの行だけ、その中の URL のエスケープ | TestRemoveCachedURL, TestRemoveRefused, TestRemoveReturnPath, TestIndexRemoveButtons, TestInvalidateReportsRemoval | |
| P5 | シグナル | SIGUSR1/SIGUSR2、SIGTERM と SIGINT と SIGHUP(待ち受けをやめ、終了コード 0) | TestSetupReloadSignals, TestRunStopsOnSignal | |
| P6 | ログ | レベル、`logFile`、パーミッション、開き直し | TestLogfGatesByCategory, TestLogFileWriterReopen*, TestLogFilePermissions, TestRunLogFileWritten | |
| P7 | パスワードの表示 | `-v`、`/polipo/config`、ログ | TestPasswordEntriesAreRedacted, TestParentProxyPasswordHidden, TestInvalidParentProxyWarningHidesPassword | |
| P8 | アクセスログ(`accessLogFile`) | 既定で無効、`cache` の各値(`hit`、`relaxTransparency`・`proxyOffline`・オリジンの失敗による `stale`、`revalidated`、クライアント自身の条件付きリクエストへのオリジンの 304 と、キャッシュが無いときの 502/504 を含む `miss`)、拒否したリクエストとローカルページには `cache` が無いこと、各欄と開始時刻、URL 中のパスワード、CONNECT(先に届いたデータを含むトンネルのバイト数、Hijack の前と後での拒否)、途中で切れた本文、逐次転送が保たれること、書き込みの失敗、ファイルの作成・権限・開き直し | TestAccessLog*, TestRunAccessLogFileError, TestRunAccessLogFileCreated, TestReopenAll, TestSetAllKeys | |

## 9. 機能以外(ISO/IEC 25010)

| 品質特性 | go-polipo での観点 | テスト |
|---|---|---|
| セキュリティ | オープンプロキシ、SSRF/DNS リバインディング(R4)、XST(TRACE)、ローカルページへのクロスサイト POST、エラー本文、パスワード(P7) | 挙げた行を参照 |
| 信頼性 | オリジンの障害(N1)、オフライン(6節)、ゴルーチン内の panic | |
| 性能効率 | 本文全体をためずに流す、同時実行の上限(C6) | TestStoreStreamsBodyWhileCaching |
| 互換性 | Polipo のディスクキャッシュ形式、設定の書き方 | TestCachePathGeneration, TestLoadConfig |
| 移植性 | Linux、Windows(SIGUSR がない、`polipo.exe`) | CI は Linux(`-race` 付き)と Windows でテストを実行する。Unix 専用のテストは Windows では飛ばす |

## わかっている抜け

上の表から集めたものです。次にテストに取り組む人のために並べておきます:S5 ディスクがいっぱいのとき。

# 配布と真正性の検証

現在の配布対象は Git のソースアーカイブです。実行バイナリやインストーラーを追加する場合は、配布形式に応じた署名と検証を公開前に追加してください。

## 配布対象の棚卸し

2026-12-31 に GitHub Releases と追跡ファイルを確認しました。公開済み Release はありません。追跡ファイルに実行バイナリ、インストーラー、パッケージアーカイブはありません。今後タグから生成して公開する対象はソース ZIP と SHA256SUMS です。

確認範囲は対象コミットの Git 追跡ファイル名と GitHub Releases API の一覧です。拡張子による確認は .exe、.dll、.msi、.msix、.apk、.aab、.whl、.zip、.tar、.gz、.nupkg、.tgz を対象とします。ファイル内容や外部配布先は対象外です。

新しい配布形式を追加するときは、形式ごとの署名と検証を公開ゲートに追加し、公開済み成果物も棚卸ししてください。

## 配布担当者

1. 配布するコミットが `main` に含まれることを確認します。
2. `v1.2.3` の形式でタグを作成して GitHub に送信します。
3. Actions の `Release source archive` が成功し、Release に ZIP と `SHA256SUMS` が掲載されたことを確認します。

ワークフローは両方の成果物に GitHub Artifact Attestation を付け、公開前にチェックサムと署名元ワークフローを検証します。リポジトリで attestations を利用できない場合、公開は失敗します。権限と利用条件を管理者が確認してください。

## 利用者

GitHub CLI をインストールし、`gh auth status` で GitHub への認証状態を確認します。未認証の場合は `gh auth login` を実行し、認証後に状態を再確認します。Release から ZIP と `SHA256SUMS` を同じディレクトリに保存し、そのディレクトリで次を実行します。

```sh
gh attestation verify SHA256SUMS --repo tomiya7688/Json-like-comment-outs --signer-workflow tomiya7688/Json-like-comment-outs/.github/workflows/release.yml
gh attestation verify Json-like-comment-outs-v1.2.3.zip --repo tomiya7688/Json-like-comment-outs --signer-workflow tomiya7688/Json-like-comment-outs/.github/workflows/release.yml
sha256sum --check SHA256SUMS
```

ZIP 名は取得したバージョンに置き換えます。Windows で `sha256sum` がない場合は、次の PowerShell で対象 ZIP 名とハッシュを照合します。

```powershell
$zip = 'Json-like-comment-outs-v1.2.3.zip'
$lines = @(Get-Content -LiteralPath SHA256SUMS | Where-Object { ($_ -split '\s+', 2)[1] -eq $zip })
if ($lines.Count -ne 1) { throw '対象 ZIP の行が一意に見つかりません' }
$expected = ($lines[0] -split '\s+', 2)[0]
if ((Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash -ne $expected) { throw 'SHA256 が一致しません' }
```

いずれかの検証が失敗した場合は展開・実行を止め、Release の配布元を確認してください。過去の未署名成果物はこの手順で検証できません。

# sendto.ps1

現在のユーザーのエクスプローラーの「送る」メニューに、`dist` 配下の実行ファイルへのショートカットを登録します。

## 登録

リポジトリのルートで、初回は `bash scripts/build.sh` を実行してビルドします。次にWindowsのPowerShellで登録内容を確認し、登録します。

```powershell
# 変更内容を確認する（実際には登録しない）
./scripts/sendto.ps1 -WhatIf

# 全件を登録・更新する
./scripts/sendto.ps1
```

## アプリを選んで登録する

`-App` にアプリ名を指定します。複数指定する場合はカンマで区切ります。

```powershell
./scripts/sendto.ps1 -App wt,vscode,zed
```

再実行すると設定が変わったショートカットだけを更新します。同じ場所で再ビルドした場合は再登録不要です。リポジトリを移動した場合は、移動先で再実行してリンク先を更新します。

## 登録状況を確認する

```powershell
# 全件の状態とリンク先を表示する
./scripts/sendto.ps1 -List

# wtだけを確認する
./scripts/sendto.ps1 -List -App wt
```

| Status | 意味 |
| --- | --- |
| `Registered` | 登録済みで設定が一致している |
| `Not registered` | ショートカットがない |
| `Needs update` | リンク先や引数などの設定が異なる |
| `Missing target` | `dist` に対象の実行ファイルがない |
| `Conflict` | 同名の管理対象外のファイルなどがある |

登録時に実行ファイルが見つからない場合は、そのアプリをスキップして残りの処理を続けます。ビルド後に再実行してください。

## 登録を解除する

```powershell
# 一括解除の対象を確認する
./scripts/sendto.ps1 -Remove -WhatIf

# wtだけを解除する
./scripts/sendto.ps1 -Remove -App wt

# 管理対象のショートカットをすべて解除する
./scripts/sendto.ps1 -Remove
```

更新・解除の対象は、ショートカットの説明欄が `windows-go-tools/<アプリ名>` と一致するものだけです。同名の管理対象外のショートカットは警告を表示してスキップします。

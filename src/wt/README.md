# wt

エクスプローラーの「送る」から選択したフォルダをWindows Terminalで開きます。

## 動作仕様

- ファイルを選択した場合は親フォルダを開く。
- 重複を除き、受け取った順にフォルダごとに1つのタブを開く。
- 無効なパスは除外し、すべて無効なら起動しない。
- 引数なしの場合はWindows Terminalを通常起動する。

## ビルド

```bash
bash scripts/build.sh
```

`dist/wt.exe`が生成されます。

## SendTo

Windows Terminalのアプリ実行エイリアス`wt.exe`を有効にします。
`shell:sendto`を開き、`dist\wt.exe`へのショートカットを作成します。

## テスト

```bash
go test ./src/wt
```

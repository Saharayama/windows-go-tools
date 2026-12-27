# devmode

Windows 11の開発者モードを確認・切り替えるCLIです。

## 使い方

```text
devmode           現在の状態を表示
devmode status    現在の状態を表示
devmode on        有効化
devmode off       無効化
devmode --help    ヘルプを表示
```

- 状態が一致する場合は変更しない。
- 権限昇格が必要な場合はWindows標準の `sudo.exe` を使用する。
- sudoは「入力を無効にする」または「インライン」モードが必要。
- グループポリシーによる管理下では変更できない。
- 終了コードは正常時 `0`、エラー時 `1`。

## ビルド

```bash
bash scripts/build.sh
```

`dist/devmode.exe` が生成されます。

## テスト

```bash
go test ./src/devmode
```

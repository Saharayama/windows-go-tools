# Unpack

7-Zipを使用するWindows用の圧縮ファイル展開ツールです。

**展開成功時は元の圧縮ファイルを完全削除します。**
信頼できない圧縮ファイルには使用しないでください。

## 動作仕様

- 対応拡張子：`.zip`、`.7z`、`.gz`、`.tar`、`.zst`
- 元ファイルと同じ場所に、最後の拡張子を除いた名前のフォルダを作成して展開する。
- 展開先が既に存在する場合やエラー発生時は、後続の処理を中断する。
- 展開失敗・キャンセル時は元ファイルを残し、安全に削除できる空の展開先のみ削除する。
- 7-Zipのパス：`C:\Program Files\7-Zip\7z.exe`

## ビルド

```bash
bash scripts/build.sh
```

`dist/unpack.exe` が生成されます。

## CLI

`unpack.exe` をPATHの通ったディレクトリに配置します。

```bash
unpack example.zip
unpack *.zip
unpack --help
```

`--pause-on-error` を指定すると、エラー時に入力を待ちます。
終了コードは正常時 `0`、エラー時 `1` です。

## SendTo

`shell:sendto` を開き、以下をリンク先としたショートカットを作成します。
実行ファイルのパスは配置場所に合わせて変更してください。

```text
"C:\Tools\unpack.exe" --pause-on-error
```

## テスト

```bash
go test ./src/unpack
```

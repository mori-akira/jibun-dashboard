## ダッシュボード

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "ダッシュボード"
        salary("給与を参照する")
        financialAsset("金融資産を参照する")
        qualification("資格を参照する")
        vocabulary("ボキャブラリーを参照する")
    end

    user --> salary
    user --> financialAsset
    user --> qualification
    user --> vocabulary
```

## 給与

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "給与"
        summary("給与サマリーを参照する")
        payslip("給与明細を参照する")
        edit("給与情報を更新する")

        yearIncomeSummary("年収サマリー")
        overtimeSummary("残業サマリー")
        structureSummary("構成サマリー")
        compareSummary("比較サマリー")
        payslipSummary("給与明細サマリー")
        formEdit("フォーム編集")
        jsonEdit("JSON編集")
        uploadOcrEdit("アップロード＆OCR")
    end

    user --> summary
    user --> payslip
    user --> edit

    summary ..> : include yearIncomeSummary
    summary ..> : include overtimeSummary
    summary ..> : include structureSummary
    summary ..> : include compareSummary
    summary ..> : include payslipSummary

    formEdit ..> : extend edit
    jsonEdit ..> : extend edit
    uploadOcrEdit ..> : extend edit
```

## 金融資産

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "金融資産"
        summary("金融資産サマリーを参照する")
        holdings("保有銘柄を参照する")
        updatePrices("価格を更新する")
        edit("保有銘柄を更新する")
        import("保有銘柄を取り込む")

        valuationSummary("評価額サマリー")
        transitionSummary("推移サマリー")
        compositionSummary("構成サマリー")
        search("条件検索")
        detail("銘柄詳細")
        csvImport("CSVアップロード")
        importHistory("取込履歴の管理")
    end

    user --> summary
    user --> holdings
    user --> updatePrices
    user --> edit
    user --> import

    summary ..> : include valuationSummary
    summary ..> : include transitionSummary
    summary ..> : include compositionSummary

    search ..> : extend holdings
    detail ..> : extend holdings

    import ..> : include csvImport
    importHistory ..> : extend import
```

## 資格

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "資格"
        view("資格を参照する")
        edit("資格情報を更新する")

        acquired("現在の資格")
        planning("近い未来の資格")
        dream("遠い未来の資格")
    end

    user --> view
    user --> edit

    view ..> : include acquired
    view ..> : include planning
    view ..> : include dream
```

## ボキャブラリー

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "ボキャブラリー"
        view("ボキャブラリーを参照する")
        edit("ボキャブラリーを更新する")
        quiz("クイズを出題する")
        check("チェック結果を確認する")

        quizHistory("クイズ履歴")
    end

    user --> view
    user --> edit
    user --> quiz
    user --> check

    quizHistory ..> : extend quiz
```

## 単語帳

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "単語帳"
        view("単語帳を参照する")
        edit("単語帳を更新する")
        quiz("クイズを出題する")
        check("チェック結果を確認する")

        bookEdit("単語帳の編集")
        cardEdit("カードの編集")
        quizHistory("クイズ履歴")
    end

    user --> view
    user --> edit
    user --> quiz
    user --> check

    bookEdit ..> : extend edit
    cardEdit ..> : extend edit

    quizHistory ..> : extend quiz
```

## 体重

```mermaid
usecase-beta
    direction LR

    actor user("ユーザ")

    systemBoundary "体重"
        view("体重を参照する")
        edit("体重を更新する")

        calendar("カレンダー")
        transition("推移グラフ")
        record("体重の記録・修正")
        delete("体重の削除")

        goal("目標体重を設定する")
        goalLine("目標までの差とグラフの目標線")

        remind("未入力の通知を受け取る")
        reminderTimes("通知時刻の設定")
        pushSetting("端末ごとのプッシュ通知のオン・オフ")
    end

    user --> view
    user --> edit

    view ..> : include calendar
    view ..> : include transition

    record ..> : extend edit
    delete ..> : extend edit

    user --> goal
    goalLine ..> : extend view

    user --> remind
    remind ..> : include reminderTimes
    remind ..> : include pushSetting
```

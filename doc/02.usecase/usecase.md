## ダッシュボード

```mermaid
graph LR

    subgraph "ダッシュボード"
        user((ユーザ))
        salary[給与を参照する]
        financialAsset[金融資産を参照する]
        qualification[資格を参照する]
        vocabulary[ボキャブラリーを参照する]
    end

    user --- salary
    user --- financialAsset
    user --- qualification
    user --- vocabulary
```

## 給与

```mermaid
graph LR

    subgraph "給与"
        user((ユーザ))
        summary[給与サマリーを参照する]
        payslip[給与明細を参照する]
        edit[給与情報を更新する]

        yearIncomeSummary(年収サマリー)
        overtimeSummary(残業サマリー)
        structureSummary(構成サマリー)
        compareSummary(比較サマリー)
        payslipSummary(給与明細サマリー)

        formEdit(フォーム編集)
        jsonEdit(JSON編集)
        uploadOcrEdit(アップロード＆OCR)
    end

    user --- summary
    user --- payslip
    user --- edit

    summary -.- yearIncomeSummary
    summary -.- overtimeSummary
    summary -.- structureSummary
    summary -.- compareSummary
    summary -.- payslipSummary

    edit -.- formEdit
    edit -.- jsonEdit
    edit -.- uploadOcrEdit
```

## 金融資産

```mermaid
graph LR

    subgraph "金融資産"
        user((ユーザ))
        summary[金融資産サマリーを参照する]
        holdings[保有銘柄を参照する]
        updatePrices[価格を更新する]
        edit[保有銘柄を更新する]
        import[保有銘柄を取り込む]

        valuationSummary(評価額サマリー)
        transitionSummary(推移サマリー)
        compositionSummary(構成サマリー)

        search(条件検索)
        detail(銘柄詳細)

        csvImport(CSVアップロード)
        importHistory(取込履歴の管理)
    end

    user --- summary
    user --- holdings
    user --- updatePrices
    user --- edit
    user --- import

    summary -.- valuationSummary
    summary -.- transitionSummary
    summary -.- compositionSummary

    holdings -.- search
    holdings -.- detail

    import -.- csvImport
    import -.- importHistory
```

## 資格

```mermaid
graph LR

    subgraph "資格"
        user((ユーザ))
        view[資格を参照する]
        edit[資格情報を更新する]

        acquired(現在の資格)
        planning(近い未来の資格)
        dream(遠い未来の資格)
    end

    user --- view
    user --- edit

    view -.- acquired
    view -.- planning
    view -.- dream
```

## ボキャブラリー

```mermaid
graph LR

    subgraph "ボキャブラリー"
        user((ユーザ))
        view[ボキャブラリーを参照する]
        edit[ボキャブラリーを更新する]
        quiz[クイズを出題する]
    end

    user --- view
    user --- edit
    user --- quiz
```

## 単語帳

```mermaid
graph LR

    subgraph "単語帳"
        user((ユーザ))
        view[単語帳を参照する]
        edit[単語帳を更新する]
        quiz[クイズを出題する]
        check[チェック結果を確認する]

        bookEdit(単語帳の編集)
        cardEdit(カードの編集)

        quizHistory(クイズ履歴)
    end

    user --- view
    user --- edit
    user --- quiz
    user --- check

    edit -.- bookEdit
    edit -.- cardEdit

    quiz -.- quizHistory
```

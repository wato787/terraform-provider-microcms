resource "microcms_api" "categories" {
  name     = "カテゴリー"
  endpoint = "categories"
  type     = "list"

  field {
    id       = "title"
    name     = "カテゴリー名"
    kind     = "text"
    required = true
  }
}

resource "microcms_api" "articles" {
  name     = "記事"
  endpoint = "articles"
  type     = "list"

  field {
    id       = "title"
    name     = "見出し"
    kind     = "text"
    required = true
    options_json = jsonencode({
      textSizeLimitValidation = { textSize = { min = 1, max = 80 } }
    })
  }

  field {
    id   = "summary"
    name = "概要"
    kind = "textArea"
  }

  field {
    id   = "body"
    name = "本文"
    kind = "richEditorV2"
    options_json = jsonencode({
      richEditorV2Options = ["headerTwo", "bold", "link", "image"]
    })
  }

  field {
    id   = "gallery"
    name = "ギャラリー"
    kind = "mediaList"
    options_json = jsonencode({
      mediaListLayout = "GRID_2"
    })
  }

  # Enable only on a plan supporting file fields.
  # field {
  #   id   = "attachment"
  #   name = "添付資料"
  #   kind = "file"
  # }

  field {
    id           = "eventDate"
    name         = "開催日"
    kind         = "date"
    options_json = jsonencode({ dateFormat = true })
  }

  field {
    id   = "priority"
    name = "優先度"
    kind = "number"
    options_json = jsonencode({
      initialValue              = 10
      numberSizeLimitValidation = { numberSize = { min = 0, max = 100 } }
    })
  }

  field {
    id           = "featured"
    name         = "おすすめ"
    kind         = "boolean"
    options_json = jsonencode({ initialValue = true })
  }

  field {
    id   = "format"
    name = "記事種別"
    kind = "select"
    options_json = jsonencode({
      multipleSelect = false
      selectItems = [
        { id = "article001", value = "お知らせ" },
        { id = "article002", value = "インタビュー" }
      ]
      initialValue = ["article001"]
    })
  }

  field {
    id           = "category"
    name         = "主カテゴリー"
    kind         = "relation"
    reference    = microcms_api.categories.endpoint
    options_json = jsonencode({ listViewFieldId = "title" })
  }

  field {
    id        = "related"
    name      = "関連カテゴリー"
    kind      = "relationList"
    reference = microcms_api.categories.endpoint
    options_json = jsonencode({
      relationListCountLimitValidation = { relationListCount = { max = 4 } }
    })
  }

  # Replace the example URL with your own extension before applying.
  field {
    id           = "extension"
    name         = "拡張フィールド"
    kind         = "iframe"
    options_json = jsonencode({ iframeUrl = "https://example.org/" })
  }

  custom_field {
    id      = "card"
    name    = "カード"
    columns = [["heading"], ["photo"]]

    field {
      id   = "heading"
      name = "タイトル"
      kind = "text"
    }

    field {
      id   = "photo"
      name = "画像"
      kind = "media"
      options_json = jsonencode({
        imageSizeValidation = { imageSize = { width = 640 } }
      })
    }
  }

  field {
    id           = "cover"
    name         = "表紙"
    kind         = "custom"
    options_json = jsonencode({ customFieldId = "card" })
  }

  field {
    id   = "cards"
    name = "関連記事カード"
    kind = "repeater"
    options_json = jsonencode({
      customFieldIds               = ["card"]
      repeaterCountLimitValidation = { repeatCount = { min = 1, max = 5 } }
    })
  }
}

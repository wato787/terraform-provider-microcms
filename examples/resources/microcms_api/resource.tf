resource "microcms_api" "notes" {
  name     = "Notes"
  endpoint = "notes"
  type     = "list"

  field {
    id       = "title"
    name     = "Title"
    kind     = "text"
    required = true
  }
}

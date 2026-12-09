// Smart user group example
resource "jamfpro_smart_user_group" "jamfpro_smart_user_group_001" {
  name                = "tf-ghatest-usergroup-dynamic"
  is_notify_on_change = true

  site_id = 5

  criteria {
    name          = "Email Address"
    priority      = 0
    and_or        = "and"
    search_type   = "like"
    value         = "company.com"
    opening_paren = false
    closing_paren = false
  }
}

// Smart user group example with multiple criteria and no site
resource "jamfpro_smart_user_group" "jamfpro_smart_user_group_002" {
  name                = "tf-ghatest-usergroup-dynamic-testing"
  is_notify_on_change = true
  criteria {
    name          = "Email Address"
    priority      = 0
    and_or        = "and"
    search_type   = "like"
    value         = "company.com"
    opening_paren = false
    closing_paren = false
  }
  criteria {
    name          = "Managed Apple ID"
    priority      = 1
    and_or        = "and"
    search_type   = "like"
    value         = "company.com"
    opening_paren = false
    closing_paren = false
  }
}

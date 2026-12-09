// ========================================================================== //
// Smart User Groups
// ========================================================================== //

resource "jamfpro_smart_user_group" "office_users" {
  name                = "tf-testing-${var.testing_id}-office-users-${random_id.rng.hex}"
  is_notify_on_change = false

  criteria {
    name        = "Email Address"
    priority    = 0
    and_or      = "and"
    search_type = "like"
    value       = "company.com"
  }
}

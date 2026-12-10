resource "jamfpro_static_user_group" "jamfpro_static_user_group_001" {
  name                = "tf-localtest-user-group-static-01"
  is_notify_on_change = false

  site_id = 5

  assigned_user_ids = [1]
}

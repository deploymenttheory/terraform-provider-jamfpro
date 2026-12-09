data "jamfpro_static_user_group" "static_user_group_001_data" {
  id = jamfpro_static_user_group.jamfpro_static_user_group_001.id
}

output "jamfpro_static_user_group_001_id" {
  value = data.jamfpro_static_user_group.static_user_group_001_data.id
}

output "jamfpro_static_user_group_001_name" {
  value = data.jamfpro_static_user_group.static_user_group_001_data.name
}

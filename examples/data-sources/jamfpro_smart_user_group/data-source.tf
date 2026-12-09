data "jamfpro_smart_user_group" "smart_usergroup_001_data" {
  id = jamfpro_smart_user_group.jamfpro_smart_user_group_001.id
}

output "jamfpro_smart_user_group_001_id" {
  value = data.jamfpro_smart_user_group.smart_usergroup_001_data.id
}

output "jamfpro_smart_user_group_001_name" {
  value = data.jamfpro_smart_user_group.smart_usergroup_001_data.name
}

data "jamfpro_smart_user_group" "smart_usergroup_002_data" {
  name = jamfpro_smart_user_group.jamfpro_smart_user_group_002.name
}

output "jamfpro_smart_user_group_002_id" {
  value = data.jamfpro_smart_user_group.smart_usergroup_002_data.id
}

output "jamfpro_smart_user_group_002_name" {
  value = data.jamfpro_smart_user_group.smart_usergroup_002_data.name
}

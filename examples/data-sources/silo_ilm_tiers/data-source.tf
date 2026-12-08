data "silo_ilm_tiers" "available" {}

output "tier_names" {
  value = data.silo_ilm_tiers.available.tiers[*].name
}

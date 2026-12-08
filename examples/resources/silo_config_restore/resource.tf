data "silo_config_history" "recent" {
  limit = 10
}

resource "silo_config_restore" "rollback" {
  restore_id = data.silo_config_history.recent.entries[0].restore_id
}

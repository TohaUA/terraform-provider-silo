# Run it after adding a server pool to the deployment:
#   terraform apply -invoke=action.silo_pool_rebalance_start.rebalance
action "silo_pool_rebalance_start" "rebalance" {
  config {
    wait_for_completion = true
    timeout             = "12h"
  }
}

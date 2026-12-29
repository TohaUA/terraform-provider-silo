# Providers the acceptance tests install from outside this repository. The test
# runner downloads them once, before the suite starts, into a local mirror, so
# no test waits on a release download in the middle of the run.
#
# Keep the versions in step with the tests: the upgrade tests ask for
# tohaua/silo 0.1.0 by name, and take whichever hashicorp/random is here.
terraform {
  required_providers {
    silo = {
      source  = "tohaua/silo"
      version = "0.1.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }
}

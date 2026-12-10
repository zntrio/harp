package main

import rego.v1

# ------------------------------------------------------------------------------

is_template if {
    input.kind == "BundleTemplate"
}

# ------------------------------------------------------------------------------

deny contains msg if {
    not is_template
    msg = "HRP-BT-SCHEMA-00001 - The given BundleTemplate source doesn't declare a 'BundleTemplate' resource."
}

deny contains msg if {
    is_template
    not input.meta
    msg = "HRP-BT-SCHEMA-00002 - Missing 'meta' section."
}

# ------------------------------------------------------------------------------

violation contains msg if {
    not input.meta
    msg = "HRP-BT-CORE-00001 - The 'meta.name' must be defined."
}

violation contains msg if {
    secrets := input.spec.namespaces.infrastructure[_].regions[_].services[_].secrets[_]
    not secrets.description
    msg = "HRP-BT-INFRA-00001 - Infrastructure secrets must have a description."
}

# ------------------------------------------------------------------------------


package harp

import rego.v1

default matched = false

matched if {
    input.labels["to-remove"]
}

package harp

import rego.v1

default matched = false

matched if {
    input.annotations["infosec.elastic.co/v1/SecretPolicy#severity"] == "moderate"
    input.secrets.data[_].key == "cookieEncryptionKey"
}

// SPDX-License-Identifier: GPL-3.0-or-later

package validation

import "slices"

// formats are the accepted values of the format validation, apart from personal ones.
var formats = []string{
	"alpha", "alphanum", "alpha_unicode", "alphanum_unicode", "numeric", "number",
	"hexadecimal", "lowercase", "uppercase", "ascii", "printable_ascii", "multibyte", "boolean",

	"email", "url", "http_url", "uri", "urn_rfc2141", "hostname", "hostname_rfc1123", "fqdn",
	"ip", "ipv4", "ipv6", "cidr", "cidrv4", "cidrv6", "mac", "e164",

	"uuid", "uuid3", "uuid4", "uuid5", "ulid", "semver", "isbn", "isbn10", "isbn13", "issn",
	"credit_card", "btc_addr", "eth_addr",

	"base64", "base64url", "base64rawurl", "datauri", "json", "jwt", "html", "html_encoded",
	"url_encoded",

	"hex_color", "rgb", "rgba", "hsl", "hsla",

	"latitude", "longitude", "timezone", "iso3166_1_alpha2", "iso3166_1_alpha3", "iso4217",
	"bcp47_language_tag",

	"cron",
}

// personalFormats identify people, so a field that has one cannot have a default.
var personalFormats = []string{"br_cpf", "br_cnpj", "us_ssn", "us_ein"}

// IsFormat reports whether name can be used with the format validation.
func IsFormat(name string) bool {
	return slices.Contains(formats, name) || IsPersonalFormat(name)
}

// IsPersonalFormat reports whether the format identifies a person.
func IsPersonalFormat(name string) bool {
	return slices.Contains(personalFormats, name)
}

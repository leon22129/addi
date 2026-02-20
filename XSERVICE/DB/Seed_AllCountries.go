package DB

import (
	"Translator/XSERVICE/CONFIG"
	"errors"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var countriesMetadata = []map[string]interface{}{
	{
		"country_name":        "Afghanistan",
		"country_code_alpha2": "AF",
		"country_code_alpha3": "AFG",
	},
	{
		"country_name":        "Åland Islands",
		"country_code_alpha2": "AX",
		"country_code_alpha3": "ALA",
	},
	{
		"country_name":        "Albania",
		"country_code_alpha2": "AL",
		"country_code_alpha3": "ALB",
	},
	{
		"country_name":        "Algeria",
		"country_code_alpha2": "DZ",
		"country_code_alpha3": "DZA",
	},
	{
		"country_name":        "American Samoa",
		"country_code_alpha2": "AS",
		"country_code_alpha3": "ASM",
	},
	{
		"country_name":        "Andorra",
		"country_code_alpha2": "AD",
		"country_code_alpha3": "AND",
	},
	{
		"country_name":        "Angola",
		"country_code_alpha2": "AO",
		"country_code_alpha3": "AGO",
	},
	{
		"country_name":        "Anguilla",
		"country_code_alpha2": "AI",
		"country_code_alpha3": "AIA",
	},
	{
		"country_name":        "Antarctica",
		"country_code_alpha2": "AQ",
		"country_code_alpha3": "ATA",
	},
	{
		"country_name":        "Antigua and Barbuda",
		"country_code_alpha2": "AG",
		"country_code_alpha3": "ATG",
	},
	{
		"country_name":        "Argentina",
		"country_code_alpha2": "AR",
		"country_code_alpha3": "ARG",
	},
	{
		"country_name":        "Armenia",
		"country_code_alpha2": "AM",
		"country_code_alpha3": "ARM",
	},
	{
		"country_name":        "Aruba",
		"country_code_alpha2": "AW",
		"country_code_alpha3": "ABW",
	},
	{
		"country_name":        "Australia",
		"country_code_alpha2": "AU",
		"country_code_alpha3": "AUS",
	},
	{
		"country_name":        "Austria",
		"country_code_alpha2": "AT",
		"country_code_alpha3": "AUT",
	},
	{
		"country_name":        "Azerbaijan",
		"country_code_alpha2": "AZ",
		"country_code_alpha3": "AZE",
	},
	{
		"country_name":        "Bahamas",
		"country_code_alpha2": "BS",
		"country_code_alpha3": "BHS",
	},
	{
		"country_name":        "Bahrain",
		"country_code_alpha2": "BH",
		"country_code_alpha3": "BHR",
	},
	{
		"country_name":        "Bangladesh",
		"country_code_alpha2": "BD",
		"country_code_alpha3": "BGD",
	},
	{
		"country_name":        "Barbados",
		"country_code_alpha2": "BB",
		"country_code_alpha3": "BRB",
	},
	{
		"country_name":        "Belarus",
		"country_code_alpha2": "BY",
		"country_code_alpha3": "BLR",
	},
	{
		"country_name":        "Belgium",
		"country_code_alpha2": "BE",
		"country_code_alpha3": "BEL",
	},
	{
		"country_name":        "Belize",
		"country_code_alpha2": "BZ",
		"country_code_alpha3": "BLZ",
	},
	{
		"country_name":        "Benin",
		"country_code_alpha2": "BJ",
		"country_code_alpha3": "BEN",
	},
	{
		"country_name":        "Bermuda",
		"country_code_alpha2": "BM",
		"country_code_alpha3": "BMU",
	},
	{
		"country_name":        "Bhutan",
		"country_code_alpha2": "BT",
		"country_code_alpha3": "BTN",
	},
	{
		"country_name":        "Bolivia (Plurinational State of)",
		"country_code_alpha2": "BO",
		"country_code_alpha3": "BOL",
	},
	{
		"country_name":        "Bonaire, Sint Eustatius and Saba",
		"country_code_alpha2": "BQ",
		"country_code_alpha3": "BES",
	},
	{
		"country_name":        "Bosnia and Herzegovina",
		"country_code_alpha2": "BA",
		"country_code_alpha3": "BIH",
	},
	{
		"country_name":        "Botswana",
		"country_code_alpha2": "BW",
		"country_code_alpha3": "BWA",
	},
	{
		"country_name":        "Bouvet Island",
		"country_code_alpha2": "BV",
		"country_code_alpha3": "BVT",
	},
	{
		"country_name":        "Brazil",
		"country_code_alpha2": "BR",
		"country_code_alpha3": "BRA",
	},
	{
		"country_name":        "British Indian Ocean Territory",
		"country_code_alpha2": "IO",
		"country_code_alpha3": "IOT",
	},
	{
		"country_name":        "Brunei Darussalam",
		"country_code_alpha2": "BN",
		"country_code_alpha3": "BRN",
	},
	{
		"country_name":        "Bulgaria",
		"country_code_alpha2": "BG",
		"country_code_alpha3": "BGR",
	},
	{
		"country_name":        "Burkina Faso",
		"country_code_alpha2": "BF",
		"country_code_alpha3": "BFA",
	},
	{
		"country_name":        "Burundi",
		"country_code_alpha2": "BI",
		"country_code_alpha3": "BDI",
	},
	{
		"country_name":        "Cabo Verde",
		"country_code_alpha2": "CV",
		"country_code_alpha3": "CPV",
	},
	{
		"country_name":        "Cambodia",
		"country_code_alpha2": "KH",
		"country_code_alpha3": "KHM",
	},
	{
		"country_name":        "Cameroon",
		"country_code_alpha2": "CM",
		"country_code_alpha3": "CMR",
	},
	{
		"country_name":        "Canada",
		"country_code_alpha2": "CA",
		"country_code_alpha3": "CAN",
	},
	{
		"country_name":        "Cayman Islands",
		"country_code_alpha2": "KY",
		"country_code_alpha3": "CYM",
	},
	{
		"country_name":        "Central African Republic",
		"country_code_alpha2": "CF",
		"country_code_alpha3": "CAF",
	},
	{
		"country_name":        "Chad",
		"country_code_alpha2": "TD",
		"country_code_alpha3": "TCD",
	},
	{
		"country_name":        "Chile",
		"country_code_alpha2": "CL",
		"country_code_alpha3": "CHL",
	},
	{
		"country_name":        "China",
		"country_code_alpha2": "CN",
		"country_code_alpha3": "CHN",
	},
	{
		"country_name":        "Christmas Island",
		"country_code_alpha2": "CX",
		"country_code_alpha3": "CXR",
	},
	{
		"country_name":        "Cocos (Keeling) Islands",
		"country_code_alpha2": "CC",
		"country_code_alpha3": "CCK",
	},
	{
		"country_name":        "Colombia",
		"country_code_alpha2": "CO",
		"country_code_alpha3": "COL",
	},
	{
		"country_name":        "Comoros",
		"country_code_alpha2": "KM",
		"country_code_alpha3": "COM",
	},
	{
		"country_name":        "Congo",
		"country_code_alpha2": "CG",
		"country_code_alpha3": "COG",
	},
	{
		"country_name":        "Congo (Democratic Republic of the)",
		"country_code_alpha2": "CD",
		"country_code_alpha3": "COD",
	},
	{
		"country_name":        "Cook Islands",
		"country_code_alpha2": "CK",
		"country_code_alpha3": "COK",
	},
	{
		"country_name":        "Costa Rica",
		"country_code_alpha2": "CR",
		"country_code_alpha3": "CRI",
	},
	{
		"country_name":        "Croatia",
		"country_code_alpha2": "HR",
		"country_code_alpha3": "HRV",
	},
	{
		"country_name":        "Cuba",
		"country_code_alpha2": "CU",
		"country_code_alpha3": "CUB",
	},
	{
		"country_name":        "Curaçao",
		"country_code_alpha2": "CW",
		"country_code_alpha3": "CUW",
	},
	{
		"country_name":        "Cyprus",
		"country_code_alpha2": "CY",
		"country_code_alpha3": "CYP",
	},
	{
		"country_name":        "Czechia",
		"country_code_alpha2": "CZ",
		"country_code_alpha3": "CZE",
	},
	{
		"country_name":        "Denmark",
		"country_code_alpha2": "DK",
		"country_code_alpha3": "DNK",
	},
	{
		"country_name":        "Djibouti",
		"country_code_alpha2": "DJ",
		"country_code_alpha3": "DJI",
	},
	{
		"country_name":        "Dominica",
		"country_code_alpha2": "DM",
		"country_code_alpha3": "DMA",
	},
	{
		"country_name":        "Dominican Republic",
		"country_code_alpha2": "DO",
		"country_code_alpha3": "DOM",
	},
	{
		"country_name":        "Ecuador",
		"country_code_alpha2": "EC",
		"country_code_alpha3": "ECU",
	},
	{
		"country_name":        "Egypt",
		"country_code_alpha2": "EG",
		"country_code_alpha3": "EGY",
	},
	{
		"country_name":        "El Salvador",
		"country_code_alpha2": "SV",
		"country_code_alpha3": "SLV",
	},
	{
		"country_name":        "Equatorial Guinea",
		"country_code_alpha2": "GQ",
		"country_code_alpha3": "GNQ",
	},
	{
		"country_name":        "Eritrea",
		"country_code_alpha2": "ER",
		"country_code_alpha3": "ERI",
	},
	{
		"country_name":        "Estonia",
		"country_code_alpha2": "EE",
		"country_code_alpha3": "EST",
	},
	{
		"country_name":        "Eswatini",
		"country_code_alpha2": "SZ",
		"country_code_alpha3": "SWZ",
	},
	{
		"country_name":        "Ethiopia",
		"country_code_alpha2": "ET",
		"country_code_alpha3": "ETH",
	},
	{
		"country_name":        "Falkland Islands (Malvinas)",
		"country_code_alpha2": "FK",
		"country_code_alpha3": "FLK",
	},
	{
		"country_name":        "Faroe Islands",
		"country_code_alpha2": "FO",
		"country_code_alpha3": "FRO",
	},
	{
		"country_name":        "Fiji",
		"country_code_alpha2": "FJ",
		"country_code_alpha3": "FJI",
	},
	{
		"country_name":        "Finland",
		"country_code_alpha2": "FI",
		"country_code_alpha3": "FIN",
	},
	{
		"country_name":        "France",
		"country_code_alpha2": "FR",
		"country_code_alpha3": "FRA",
	},
	{
		"country_name":        "French Guiana",
		"country_code_alpha2": "GF",
		"country_code_alpha3": "GUF",
	},
	{
		"country_name":        "French Polynesia",
		"country_code_alpha2": "PF",
		"country_code_alpha3": "PYF",
	},
	{
		"country_name":        "French Southern Territories",
		"country_code_alpha2": "TF",
		"country_code_alpha3": "ATF",
	},
	{
		"country_name":        "Gabon",
		"country_code_alpha2": "GA",
		"country_code_alpha3": "GAB",
	},
	{
		"country_name":        "Gambia",
		"country_code_alpha2": "GM",
		"country_code_alpha3": "GMB",
	},
	{
		"country_name":        "Georgia",
		"country_code_alpha2": "GE",
		"country_code_alpha3": "GEO",
	},
	{
		"country_name":        "Germany",
		"country_code_alpha2": "DE",
		"country_code_alpha3": "DEU",
	},
	{
		"country_name":        "Ghana",
		"country_code_alpha2": "GH",
		"country_code_alpha3": "GHA",
	},
	{
		"country_name":        "Gibraltar",
		"country_code_alpha2": "GI",
		"country_code_alpha3": "GIB",
	},
	{
		"country_name":        "Greece",
		"country_code_alpha2": "GR",
		"country_code_alpha3": "GRC",
	},
	{
		"country_name":        "Greenland",
		"country_code_alpha2": "GL",
		"country_code_alpha3": "GRL",
	},
	{
		"country_name":        "Grenada",
		"country_code_alpha2": "GD",
		"country_code_alpha3": "GRD",
	},
	{
		"country_name":        "Guadeloupe",
		"country_code_alpha2": "GP",
		"country_code_alpha3": "GLP",
	},
	{
		"country_name":        "Guam",
		"country_code_alpha2": "GU",
		"country_code_alpha3": "GUM",
	},
	{
		"country_name":        "Guatemala",
		"country_code_alpha2": "GT",
		"country_code_alpha3": "GTM",
	},
	{
		"country_name":        "Guernsey",
		"country_code_alpha2": "GG",
		"country_code_alpha3": "GGY",
	},
	{
		"country_name":        "Guinea",
		"country_code_alpha2": "GN",
		"country_code_alpha3": "GIN",
	},
	{
		"country_name":        "Guinea-Bissau",
		"country_code_alpha2": "GW",
		"country_code_alpha3": "GNB",
	},
	{
		"country_name":        "Guyana",
		"country_code_alpha2": "GY",
		"country_code_alpha3": "GUY",
	},
	{
		"country_name":        "Haiti",
		"country_code_alpha2": "HT",
		"country_code_alpha3": "HTI",
	},
	{
		"country_name":        "Heard Island and McDonald Islands",
		"country_code_alpha2": "HM",
		"country_code_alpha3": "HMD",
	},
	{
		"country_name":        "Holy See",
		"country_code_alpha2": "VA",
		"country_code_alpha3": "VAT",
	},
	{
		"country_name":        "Honduras",
		"country_code_alpha2": "HN",
		"country_code_alpha3": "HND",
	},
	{
		"country_name":        "Hong Kong",
		"country_code_alpha2": "HK",
		"country_code_alpha3": "HKG",
	},
	{
		"country_name":        "Hungary",
		"country_code_alpha2": "HU",
		"country_code_alpha3": "HUN",
	},
	{
		"country_name":        "Iceland",
		"country_code_alpha2": "IS",
		"country_code_alpha3": "ISL",
	},
	{
		"country_name":        "India",
		"country_code_alpha2": "IN",
		"country_code_alpha3": "IND",
	},
	{
		"country_name":        "Indonesia",
		"country_code_alpha2": "ID",
		"country_code_alpha3": "IDN",
	},
	{
		"country_name":        "Iran (Islamic Republic of)",
		"country_code_alpha2": "IR",
		"country_code_alpha3": "IRN",
	},
	{
		"country_name":        "Iraq",
		"country_code_alpha2": "IQ",
		"country_code_alpha3": "IRQ",
	},
	{
		"country_name":        "Ireland",
		"country_code_alpha2": "IE",
		"country_code_alpha3": "IRL",
	},
	{
		"country_name":        "Isle of Man",
		"country_code_alpha2": "IM",
		"country_code_alpha3": "IMN",
	},
	{
		"country_name":        "Israel",
		"country_code_alpha2": "IL",
		"country_code_alpha3": "ISR",
	},
	{
		"country_name":        "Italy",
		"country_code_alpha2": "IT",
		"country_code_alpha3": "ITA",
	},
	{
		"country_name":        "Jamaica",
		"country_code_alpha2": "JM",
		"country_code_alpha3": "JAM",
	},
	{
		"country_name":        "Japan",
		"country_code_alpha2": "JP",
		"country_code_alpha3": "JPN",
	},
	{
		"country_name":        "Jersey",
		"country_code_alpha2": "JE",
		"country_code_alpha3": "JEY",
	},
	{
		"country_name":        "Jordan",
		"country_code_alpha2": "JO",
		"country_code_alpha3": "JOR",
	},
	{
		"country_name":        "Kazakhstan",
		"country_code_alpha2": "KZ",
		"country_code_alpha3": "KAZ",
	},
	{
		"country_name":        "Kenya",
		"country_code_alpha2": "KE",
		"country_code_alpha3": "KEN",
	},
	{
		"country_name":        "Kiribati",
		"country_code_alpha2": "KI",
		"country_code_alpha3": "KIR",
	},
	{
		"country_name":        "Korea (Democratic People's Republic of)",
		"country_code_alpha2": "KP",
		"country_code_alpha3": "PRK",
	},
	{
		"country_name":        "Korea (Republic of)",
		"country_code_alpha2": "KR",
		"country_code_alpha3": "KOR",
	},
	{
		"country_name":        "Kuwait",
		"country_code_alpha2": "KW",
		"country_code_alpha3": "KWT",
	},
	{
		"country_name":        "Kyrgyzstan",
		"country_code_alpha2": "KG",
		"country_code_alpha3": "KGZ",
	},
	{
		"country_name":        "Lao People's Democratic Republic",
		"country_code_alpha2": "LA",
		"country_code_alpha3": "LAO",
	},
	{
		"country_name":        "Latvia",
		"country_code_alpha2": "LV",
		"country_code_alpha3": "LVA",
	},
	{
		"country_name":        "Lebanon",
		"country_code_alpha2": "LB",
		"country_code_alpha3": "LBN",
	},
	{
		"country_name":        "Lesotho",
		"country_code_alpha2": "LS",
		"country_code_alpha3": "LSO",
	},
	{
		"country_name":        "Liberia",
		"country_code_alpha2": "LR",
		"country_code_alpha3": "LBR",
	},
	{
		"country_name":        "Libya",
		"country_code_alpha2": "LY",
		"country_code_alpha3": "LBY",
	},
	{
		"country_name":        "Liechtenstein",
		"country_code_alpha2": "LI",
		"country_code_alpha3": "LIE",
	},
	{
		"country_name":        "Lithuania",
		"country_code_alpha2": "LT",
		"country_code_alpha3": "LTU",
	},
	{
		"country_name":        "Luxembourg",
		"country_code_alpha2": "LU",
		"country_code_alpha3": "LUX",
	},
	{
		"country_name":        "Macao",
		"country_code_alpha2": "MO",
		"country_code_alpha3": "MAC",
	},
	{
		"country_name":        "Madagascar",
		"country_code_alpha2": "MG",
		"country_code_alpha3": "MDG",
	},
	{
		"country_name":        "Malawi",
		"country_code_alpha2": "MW",
		"country_code_alpha3": "MWI",
	},
	{
		"country_name":        "Malaysia",
		"country_code_alpha2": "MY",
		"country_code_alpha3": "MYS",
	},
	{
		"country_name":        "Maldives",
		"country_code_alpha2": "MV",
		"country_code_alpha3": "MDV",
	},
	{
		"country_name":        "Mali",
		"country_code_alpha2": "ML",
		"country_code_alpha3": "MLI",
	},
	{
		"country_name":        "Malta",
		"country_code_alpha2": "MT",
		"country_code_alpha3": "MLT",
	},
	{
		"country_name":        "Marshall Islands",
		"country_code_alpha2": "MH",
		"country_code_alpha3": "MHL",
	},
	{
		"country_name":        "Martinique",
		"country_code_alpha2": "MQ",
		"country_code_alpha3": "MTQ",
	},
	{
		"country_name":        "Mauritania",
		"country_code_alpha2": "MR",
		"country_code_alpha3": "MRT",
	},
	{
		"country_name":        "Mauritius",
		"country_code_alpha2": "MU",
		"country_code_alpha3": "MUS",
	},
	{
		"country_name":        "Mayotte",
		"country_code_alpha2": "YT",
		"country_code_alpha3": "MYT",
	},
	{
		"country_name":        "Mexico",
		"country_code_alpha2": "MX",
		"country_code_alpha3": "MEX",
	},
	{
		"country_name":        "Micronesia (Federated States of)",
		"country_code_alpha2": "FM",
		"country_code_alpha3": "FSM",
	},
	{
		"country_name":        "Moldova (Republic of)",
		"country_code_alpha2": "MD",
		"country_code_alpha3": "MDA",
	},
	{
		"country_name":        "Monaco",
		"country_code_alpha2": "MC",
		"country_code_alpha3": "MCO",
	},
	{
		"country_name":        "Mongolia",
		"country_code_alpha2": "MN",
		"country_code_alpha3": "MNG",
	},
	{
		"country_name":        "Montenegro",
		"country_code_alpha2": "ME",
		"country_code_alpha3": "MNE",
	},
	{
		"country_name":        "Montserrat",
		"country_code_alpha2": "MS",
		"country_code_alpha3": "MSR",
	},
	{
		"country_name":        "Morocco",
		"country_code_alpha2": "MA",
		"country_code_alpha3": "MAR",
	},
	{
		"country_name":        "Mozambique",
		"country_code_alpha2": "MZ",
		"country_code_alpha3": "MOZ",
	},
	{
		"country_name":        "Myanmar",
		"country_code_alpha2": "MM",
		"country_code_alpha3": "MMR",
	},
	{
		"country_name":        "Namibia",
		"country_code_alpha2": "NA",
		"country_code_alpha3": "NAM",
	},
	{
		"country_name":        "Nauru",
		"country_code_alpha2": "NR",
		"country_code_alpha3": "NRU",
	},
	{
		"country_name":        "Nepal",
		"country_code_alpha2": "NP",
		"country_code_alpha3": "NPL",
	},
	{
		"country_name":        "Netherlands",
		"country_code_alpha2": "NL",
		"country_code_alpha3": "NLD",
	},
	{
		"country_name":        "New Caledonia",
		"country_code_alpha2": "NC",
		"country_code_alpha3": "NCL",
	},
	{
		"country_name":        "New Zealand",
		"country_code_alpha2": "NZ",
		"country_code_alpha3": "NZL",
	},
	{
		"country_name":        "Nicaragua",
		"country_code_alpha2": "NI",
		"country_code_alpha3": "NIC",
	},
	{
		"country_name":        "Niger",
		"country_code_alpha2": "NE",
		"country_code_alpha3": "NER",
	},
	{
		"country_name":        "Nigeria",
		"country_code_alpha2": "NG",
		"country_code_alpha3": "NGA",
	},
	{
		"country_name":        "Niue",
		"country_code_alpha2": "NU",
		"country_code_alpha3": "NIU",
	},
	{
		"country_name":        "Norfolk Island",
		"country_code_alpha2": "NF",
		"country_code_alpha3": "NFK",
	},
	{
		"country_name":        "North Macedonia",
		"country_code_alpha2": "MK",
		"country_code_alpha3": "MKD",
	},
	{
		"country_name":        "Northern Mariana Islands",
		"country_code_alpha2": "MP",
		"country_code_alpha3": "MNP",
	},
	{
		"country_name":        "Norway",
		"country_code_alpha2": "NO",
		"country_code_alpha3": "NOR",
	},
	{
		"country_name":        "Oman",
		"country_code_alpha2": "OM",
		"country_code_alpha3": "OMN",
	},
	{
		"country_name":        "Pakistan",
		"country_code_alpha2": "PK",
		"country_code_alpha3": "PAK",
	},
	{
		"country_name":        "Palau",
		"country_code_alpha2": "PW",
		"country_code_alpha3": "PLW",
	},
	{
		"country_name":        "Palestine, State of",
		"country_code_alpha2": "PS",
		"country_code_alpha3": "PSE",
	},
	{
		"country_name":        "Panama",
		"country_code_alpha2": "PA",
		"country_code_alpha3": "PAN",
	},
	{
		"country_name":        "Papua New Guinea",
		"country_code_alpha2": "PG",
		"country_code_alpha3": "PNG",
	},
	{
		"country_name":        "Paraguay",
		"country_code_alpha2": "PY",
		"country_code_alpha3": "PRY",
	},
	{
		"country_name":        "Peru",
		"country_code_alpha2": "PE",
		"country_code_alpha3": "PER",
	},
	{
		"country_name":        "Philippines",
		"country_code_alpha2": "PH",
		"country_code_alpha3": "PHL",
	},
	{
		"country_name":        "Pitcairn",
		"country_code_alpha2": "PN",
		"country_code_alpha3": "PCN",
	},
	{
		"country_name":        "Poland",
		"country_code_alpha2": "PL",
		"country_code_alpha3": "POL",
	},
	{
		"country_name":        "Portugal",
		"country_code_alpha2": "PT",
		"country_code_alpha3": "PRT",
	},
	{
		"country_name":        "Puerto Rico",
		"country_code_alpha2": "PR",
		"country_code_alpha3": "PRI",
	},
	{
		"country_name":        "Qatar",
		"country_code_alpha2": "QA",
		"country_code_alpha3": "QAT",
	},
	{
		"country_name":        "Réunion",
		"country_code_alpha2": "RE",
		"country_code_alpha3": "REU",
	},
	{
		"country_name":        "Romania",
		"country_code_alpha2": "RO",
		"country_code_alpha3": "ROU",
	},
	{
		"country_name":        "Russian Federation",
		"country_code_alpha2": "RU",
		"country_code_alpha3": "RUS",
	},
	{
		"country_name":        "Rwanda",
		"country_code_alpha2": "RW",
		"country_code_alpha3": "RWA",
	},
	{
		"country_name":        "Saint Barthélemy",
		"country_code_alpha2": "BL",
		"country_code_alpha3": "BLM",
	},
	{
		"country_name":        "Saint Helena, Ascension and Tristan da Cunha",
		"country_code_alpha2": "SH",
		"country_code_alpha3": "SHN",
	},
	{
		"country_name":        "Saint Kitts and Nevis",
		"country_code_alpha2": "KN",
		"country_code_alpha3": "KNA",
	},
	{
		"country_name":        "Saint Lucia",
		"country_code_alpha2": "LC",
		"country_code_alpha3": "LCA",
	},
	{
		"country_name":        "Saint Martin (French part)",
		"country_code_alpha2": "MF",
		"country_code_alpha3": "MAF",
	},
	{
		"country_name":        "Saint Pierre and Miquelon",
		"country_code_alpha2": "PM",
		"country_code_alpha3": "SPM",
	},
	{
		"country_name":        "Saint Vincent and the Grenadines",
		"country_code_alpha2": "VC",
		"country_code_alpha3": "VCT",
	},
	{
		"country_name":        "Samoa",
		"country_code_alpha2": "WS",
		"country_code_alpha3": "WSM",
	},
	{
		"country_name":        "San Marino",
		"country_code_alpha2": "SM",
		"country_code_alpha3": "SMR",
	},
	{
		"country_name":        "Sao Tome and Principe",
		"country_code_alpha2": "ST",
		"country_code_alpha3": "STP",
	},
	{
		"country_name":        "Saudi Arabia",
		"country_code_alpha2": "SA",
		"country_code_alpha3": "SAU",
	},
	{
		"country_name":        "Senegal",
		"country_code_alpha2": "SN",
		"country_code_alpha3": "SEN",
	},
	{
		"country_name":        "Serbia",
		"country_code_alpha2": "RS",
		"country_code_alpha3": "SRB",
	},
	{
		"country_name":        "Seychelles",
		"country_code_alpha2": "SC",
		"country_code_alpha3": "SYC",
	},
	{
		"country_name":        "Sierra Leone",
		"country_code_alpha2": "SL",
		"country_code_alpha3": "SLE",
	},
	{
		"country_name":        "Singapore",
		"country_code_alpha2": "SG",
		"country_code_alpha3": "SGP",
	},
	{
		"country_name":        "Sint Maarten (Dutch part)",
		"country_code_alpha2": "SX",
		"country_code_alpha3": "SXM",
	},
	{
		"country_name":        "Slovakia",
		"country_code_alpha2": "SK",
		"country_code_alpha3": "SVK",
	},
	{
		"country_name":        "Slovenia",
		"country_code_alpha2": "SI",
		"country_code_alpha3": "SVN",
	},
	{
		"country_name":        "Solomon Islands",
		"country_code_alpha2": "SB",
		"country_code_alpha3": "SLB",
	},
	{
		"country_name":        "Somalia",
		"country_code_alpha2": "SO",
		"country_code_alpha3": "SOM",
	},
	{
		"country_name":        "South Africa",
		"country_code_alpha2": "ZA",
		"country_code_alpha3": "ZAF",
	},
	{
		"country_name":        "South Georgia and the South Sandwich Islands",
		"country_code_alpha2": "GS",
		"country_code_alpha3": "SGS",
	},
	{
		"country_name":        "South Sudan",
		"country_code_alpha2": "SS",
		"country_code_alpha3": "SSD",
	},
	{
		"country_name":        "Spain",
		"country_code_alpha2": "ES",
		"country_code_alpha3": "ESP",
	},
	{
		"country_name":        "Sri Lanka",
		"country_code_alpha2": "LK",
		"country_code_alpha3": "LKA",
	},
	{
		"country_name":        "Sudan",
		"country_code_alpha2": "SD",
		"country_code_alpha3": "SDN",
	},
	{
		"country_name":        "Suriname",
		"country_code_alpha2": "SR",
		"country_code_alpha3": "SUR",
	},
	{
		"country_name":        "Svalbard and Jan Mayen",
		"country_code_alpha2": "SJ",
		"country_code_alpha3": "SJM",
	},
	{
		"country_name":        "Sweden",
		"country_code_alpha2": "SE",
		"country_code_alpha3": "SWE",
	},
	{
		"country_name":        "Switzerland",
		"country_code_alpha2": "CH",
		"country_code_alpha3": "CHE",
	},
	{
		"country_name":        "Syrian Arab Republic",
		"country_code_alpha2": "SY",
		"country_code_alpha3": "SYR",
	},
	{
		"country_name":        "Taiwan, Province of China",
		"country_code_alpha2": "TW",
		"country_code_alpha3": "TWN",
	},
	{
		"country_name":        "Tajikistan",
		"country_code_alpha2": "TJ",
		"country_code_alpha3": "TJK",
	},
	{
		"country_name":        "Tanzania, United Republic of",
		"country_code_alpha2": "TZ",
		"country_code_alpha3": "TZA",
	},
	{
		"country_name":        "Thailand",
		"country_code_alpha2": "TH",
		"country_code_alpha3": "THA",
	},
	{
		"country_name":        "Timor-Leste",
		"country_code_alpha2": "TL",
		"country_code_alpha3": "TLS",
	},
	{
		"country_name":        "Togo",
		"country_code_alpha2": "TG",
		"country_code_alpha3": "TGO",
	},
	{
		"country_name":        "Tokelau",
		"country_code_alpha2": "TK",
		"country_code_alpha3": "TKL",
	},
	{
		"country_name":        "Tonga",
		"country_code_alpha2": "TO",
		"country_code_alpha3": "TON",
	},
	{
		"country_name":        "Trinidad and Tobago",
		"country_code_alpha2": "TT",
		"country_code_alpha3": "TTO",
	},
	{
		"country_name":        "Tunisia",
		"country_code_alpha2": "TN",
		"country_code_alpha3": "TUN",
	},
	{
		"country_name":        "Turkey",
		"country_code_alpha2": "TR",
		"country_code_alpha3": "TUR",
	},
	{
		"country_name":        "Turkmenistan",
		"country_code_alpha2": "TM",
		"country_code_alpha3": "TKM",
	},
	{
		"country_name":        "Tuvalu",
		"country_code_alpha2": "TV",
		"country_code_alpha3": "TUV",
	},
	{
		"country_name":        "Uganda",
		"country_code_alpha2": "UG",
		"country_code_alpha3": "UGA",
	},
	{
		"country_name":        "Ukraine",
		"country_code_alpha2": "UA",
		"country_code_alpha3": "UKR",
	},
	{
		"country_name":        "United Arab Emirates",
		"country_code_alpha2": "AE",
		"country_code_alpha3": "ARE",
	},
	{
		"country_name":        "United Kingdom of Great Britain and Northern Ireland",
		"country_code_alpha2": "GB",
		"country_code_alpha3": "GBR",
	},
	{
		"country_name":        "United States of America",
		"country_code_alpha2": "US",
		"country_code_alpha3": "USA",
	},
	{
		"country_name":        "Uruguay",
		"country_code_alpha2": "UY",
		"country_code_alpha3": "URY",
	},
	{
		"country_name":        "Uzbekistan",
		"country_code_alpha2": "UZ",
		"country_code_alpha3": "UZB",
	},
	{
		"country_name":        "Vanuatu",
		"country_code_alpha2": "VU",
		"country_code_alpha3": "VUT",
	},
	{
		"country_name":        "Venezuela (Bolivarian Republic of)",
		"country_code_alpha2": "VE",
		"country_code_alpha3": "VEN",
	},
	{
		"country_name":        "Viet Nam",
		"country_code_alpha2": "VN",
		"country_code_alpha3": "VNM",
	},
	{
		"country_name":        "Western Sahara",
		"country_code_alpha2": "EH",
		"country_code_alpha3": "ESH",
	},
	{
		"country_name":        "Yemen",
		"country_code_alpha2": "YE",
		"country_code_alpha3": "YEM",
	},
	{
		"country_name":        "Zambia",
		"country_code_alpha2": "ZM",
		"country_code_alpha3": "ZMB",
	},
	{
		"country_name":        "Zimbabwe",
		"country_code_alpha2": "ZW",
		"country_code_alpha3": "ZWE",
	},
}

// SeedAllCountries inserts initial country reference data into the database.
//
// Parameters:
//   - db: *gorm.DB - the GORM database connection used for executing inserts or updates.
//
// Returns:
//   - error
func SeedAllCountries(db *gorm.DB) error {
	// Check if table exists and has data
	var count int64
	if err := db.Model(&CONFIG.AllCountries{}).Count(&count).Error; err != nil {
		log.Info().Err(err).Msg("Count check failed")
		return err
	}
	log.Info().Int64("count", count).Msg("Country Metadata Existing Count")

	var countries []CONFIG.AllCountries
	for _, countryData := range countriesMetadata {
		country := CONFIG.AllCountries{}

		if name, ok := countryData["country_name"].(string); ok {
			country.CountryName = name
		} else {
			log.Error().Interface("data", countryData).Msg("SeedAllCountries Missing or invalid country_name")
			return errors.New("SeedAllCountries missing or invalid country_name")
		}

		if alpha2, ok := countryData["country_code_alpha2"].(string); ok {
			country.CountryCodeAlpha2 = alpha2
		} else {
			log.Error().Interface("data", countryData).Msg("SeedAllCountries Missing or invalid country_code_alpha2")
			return errors.New("SeedAllCountries missing or invalid country_code_alpha2")
		}

		if alpha3, ok := countryData["country_code_alpha3"].(string); ok {
			country.CountryCodeAlpha3 = alpha3
		} else {
			log.Error().Interface("data", countryData).Msg("SeedAllCountries Missing or invalid country_code_alpha3")
			return errors.New("SeedAllCountries missing or invalid country_code_alpha3")
		}

		countries = append(countries, country)
	}

	for i := range countries {
		countries[i].ID = uuid.New().String()
		countries[i].UpdatedBy = "system"
	}

	// Upsert the countries
	// Using the "ON CONFLICT" clause to handle the duplicates
	result := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "country_code_alpha2"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"country_name":        gorm.Expr("VALUES(country_name)"),
			"country_code_alpha3": gorm.Expr("VALUES(country_code_alpha3)"),
			"updated_by":          "system",
		}),
	}).Create(&countries)

	if result.Error != nil {
		log.Error().Err(result.Error).Msg("Country Metadata Upsert Failed")
		return result.Error
	}
	log.Info().Int("total_attempted", len(countries)).Int64("rows_affected", result.RowsAffected).Msg("Country Metadata Upsert Completed")
	return nil
}

module webtyp.com/mcp

go 1.26.8

require (
	webtyp.com/base64 v0.0.6
	webtyp.com/context v0.0.23
	webtyp.com/fetch v0.1.36
	webtyp.com/fmt v1.0.4
	webtyp.com/json v0.5.40
	webtyp.com/model v0.2.38
	webtyp.com/router v0.5.31
	webtyp.com/unixid v0.3.9
)

require webtyp.com/time v0.6.10

require (
	webtyp.com/calendar v0.1.1 // indirect
	webtyp.com/escape v0.1.0 // indirect
	webtyp.com/filepath v0.1.3 // indirect
	webtyp.com/files v0.0.4 // indirect
	webtyp.com/js v0.1.15 // indirect
)

// Local dev: Encode/Decode (standard, padded base64) were just added and
// aren't in the v0.0.3 tag yet.

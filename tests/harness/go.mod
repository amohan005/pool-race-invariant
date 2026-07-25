module verifier

go 1.22

require (
	connpool v0.0.0-00010101000000-000000000000
	connpoolref v0.0.0-00010101000000-000000000000
)

replace connpool => /app

replace connpoolref => ../reference

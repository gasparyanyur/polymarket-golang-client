package constants

// Access levels
const (
	L0 = 0
	L1 = 1
	L2 = 2
)

const (
	L1AuthUnavailable  = "A private key is needed to interact with this endpoint!"
	L2AuthUnavailable  = "API Credentials are needed to interact with this endpoint!"
	BuilderAuthUnavail = "Builder API Credentials needed to interact with this endpoint!"
)

const ZeroAddress = "0x0000000000000000000000000000000000000000"

const (
	ChainAMOY    = 80002
	ChainPolygon = 137
)

const EndCursor = "LTE="

// Order builder sides
const (
	BUY  = "BUY"
	SELL = "SELL"
)

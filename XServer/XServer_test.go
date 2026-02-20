package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"testing"

	"github.com/emiago/sipgo/sip"
	"github.com/stretchr/testify/assert"
)

// mockRequest creates a basic SIP INVITE request
func mockRequest(trunk string) *sip.Request {
	req := sip.NewRequest(sip.INVITE, sip.Uri{Host: "127.0.0.1"})
	req.AppendHeader(sip.NewHeader("From", "sip:123@127.0.0.1"))
	req.AppendHeader(sip.NewHeader("To", "sip:456@127.0.0.1"))
	req.AppendHeader(sip.NewHeader("Call-Id", "test-call-id"))
	req.AppendHeader(sip.NewHeader("ADDI_SPOOF_TRUNK_TEST", "true"))
	return req
}

// mockTx simulates a SIP server transaction
type mockTx struct {
	LastResponse *sip.Response
	acks         chan *sip.Request
	cancels      chan *sip.Request
	done         chan struct{}
	err          error
}

var _ sip.ServerTransaction = (*mockTx)(nil)

func newMockTx() *mockTx {
	return &mockTx{
		acks:    make(chan *sip.Request, 1),
		cancels: make(chan *sip.Request, 1),
		done:    make(chan struct{}),
	}
}

func (m *mockTx) Respond(res *sip.Response) error {
	m.LastResponse = res
	return nil
}
func (m *mockTx) Terminate()                   { close(m.done) }
func (m *mockTx) Acks() <-chan *sip.Request    { return m.acks }
func (m *mockTx) Cancels() <-chan *sip.Request { return m.cancels }
func (m *mockTx) Done() <-chan struct{}        { return m.done }
func (m *mockTx) Err() error                   { return m.err }

func mockTransaction() *mockTx {
	return newMockTx()
}

// setupMockServer builds a test TranslationServer with optional trunk ID setting
func setupMockServer(directoryTrunk, requestTrunk string, setTrunkID bool) *TranslationServer {
	dir := &CONFIG.Directory{
		PhoneNumber:  "456",
		InboundAgent: false,
	}
	if setTrunkID {
		dir.SipTrunkId = directoryTrunk
	}

	sipTrunk := &CONFIG.SIPTrunk{
		ID:          "trunk_123",
		TrunkName:   requestTrunk,
		SubClientID: "test_subclient",
	}
	subClient := &CONFIG.SubClient{
		Bucket:    "test-bucket",
		MasterKey: "client-master",
	}
	clientMap := &CONFIG.DirectoryMap{
		TelNumbers: map[string]*CONFIG.Directory{"456": dir},
	}

	Tables = &CONFIG.XTables{
		SIPTrunks: map[string]*CONFIG.SIPTrunk{requestTrunk: sipTrunk},
		SubClients: map[string]*CONFIG.SubClient{
			"test_subclient": subClient,
		},
		ClientTelMapping: map[string]*CONFIG.DirectoryMap{
			"test_subclient": clientMap,
		},
	}

	return &TranslationServer{
		metricsCollector: &MetricsCollector{},
	}
}

// ========== TEST CASES ==========

func TestSIPInvite_ValidTrunkMatch_Local(t *testing.T) {
	server := setupMockServer("local", "local", true)
	tx := mockTransaction()
	server.SIP_INVITE("local", mockRequest("local"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 200, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "OK", tx.LastResponse.Reason)
}

func TestSIPInvite_ValidTrunkMatch_GENESYS(t *testing.T) {
	server := setupMockServer("GENESYS", "GENESYS", true)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 200, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "OK", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_LocalVsGENESYS(t *testing.T) {
	server := setupMockServer("local", "GENESYS", true)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_CaseSensitivity(t *testing.T) {
	server := setupMockServer("GENESYS", "genesys", true)
	tx := mockTransaction()
	server.SIP_INVITE("genesys", mockRequest("genesys"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_EmptySipTrunkInDirectory(t *testing.T) {
	server := setupMockServer("", "GENESYS", true)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_MissingSipTrunkIdField(t *testing.T) {
	server := setupMockServer("", "GENESYS", false)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_EmptyIncomingTrunk(t *testing.T) {
	server := setupMockServer("GENESYS", "", true)
	tx := mockTransaction()
	server.SIP_INVITE("", mockRequest(""), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_TrunkMismatch_WhitespaceHandling(t *testing.T) {
	server := setupMockServer(" GENESYS ", "GENESYS", true)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	assert.Equal(t, 404, int(tx.LastResponse.StatusCode))
	assert.Equal(t, "SIP trunk mismatch", tx.LastResponse.Reason)
}

func TestSIPInvite_MetricsOnTrunkMismatch(t *testing.T) {
	vm_hostname = "host1"
	sipMetricsEnabled = true

	server := setupMockServer("GENESYS", "GENESYS", true)
	tx := mockTransaction()
	server.SIP_INVITE("GENESYS", mockRequest("GENESYS"), tx)

	assert.NotNil(t, tx.LastResponse)
	checkCounterValue(t, sipResponseCodeTotal, 1, "test_subclient", "trunk_123", vm_hostname, "200", "INVITE")
}

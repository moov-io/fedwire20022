package tests

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/moov-io/fedwire20022/gen/camt_052_001_08"
	"github.com/moov-io/fedwire20022/gen/fedwirefunds_incoming"
	"github.com/moov-io/fedwire20022/gen/fedwirefunds_outgoing"
	"github.com/moov-io/fedwire20022/gen/head_001_001_03"
	"github.com/moov-io/fedwire20022/gen/pacs_008_001_08"
	"github.com/moov-io/fedwire20022/gen/pacs_009_001_08"
	"github.com/stretchr/testify/require"
)

func TestValidate_ChoiceSamples(t *testing.T) {
	t.Run("incoming", func(t *testing.T) {
		bs, err := os.ReadFile(filepath.Join("..", "testdata", "PACS008_CustomerCreditTransfer.txt"))
		require.NoError(t, err)

		var msg fedwirefunds_incoming.FedwireFundsIncoming
		require.NoError(t, xml.Unmarshal(bs, &msg))
		require.NoError(t, msg.Validate())

		// Two messages in one choice must fail
		msg.FedwireFundsIncomingMessage.FedwireFundsConnectionCheck = &fedwirefunds_incoming.FedwireFundsConnectionCheck{}
		err = msg.Validate()
		require.ErrorContains(t, err, "FedwireFundsIncomingMessage: requires exactly one of")
		require.ErrorContains(t, err, "found 2")
	})

	t.Run("outgoing", func(t *testing.T) {
		bs, err := os.ReadFile(filepath.Join("..", "testdata", "CAMT052_AccountBalanceReport_Master.xml"))
		require.NoError(t, err)

		var msg fedwirefunds_outgoing.FedwireFundsOutgoing
		require.NoError(t, xml.Unmarshal(bs, &msg))
		require.NoError(t, msg.Validate())
	})
}

func TestValidate_EmptyIncomingMessage(t *testing.T) {
	var msg fedwirefunds_incoming.FedwireFundsIncoming
	err := msg.Validate()
	require.ErrorContains(t, err, "FedwireFundsIncomingMessage: requires exactly one of (FedwireFundsCustomerCreditTransfer, ")
}

func TestValidate_EmptyPartyChoice(t *testing.T) {
	var party head_001_001_03.Party44Choice
	require.ErrorContains(t, party.Validate(), "Party44Choice: requires exactly one of (OrgId, FIId), found 0")

	party.FIId = &head_001_001_03.BranchAndFinancialInstitutionIdentification6{}
	err := party.Validate()
	if err != nil {
		require.NotContains(t, err.Error(), "requires exactly one of (OrgId, FIId)")
	}

	party.OrgId = &head_001_001_03.PartyIdentification135{}
	require.ErrorContains(t, party.Validate(), "requires exactly one of (OrgId, FIId), found 2")
}

func TestValidate_RequiredRepeatingElements(t *testing.T) {
	t.Run("pacs.008 missing CdtTrfTxInf", func(t *testing.T) {
		bs, err := os.ReadFile(filepath.Join("..", "testdata", "PACS008_CustomerCreditTransfer.txt"))
		require.NoError(t, err)

		var msg fedwirefunds_incoming.FedwireFundsIncoming
		require.NoError(t, xml.Unmarshal(bs, &msg))

		msg.FedwireFundsIncomingMessage.FedwireFundsCustomerCreditTransfer.Document.FIToFICstmrCdtTrf.CdtTrfTxInf = nil
		err = msg.Validate()
		require.ErrorContains(t, err, "FIToFICustomerCreditTransferV08.CdtTrfTxInf: requires at least 1 occurrence(s), found 0")
		require.ErrorContains(t, err, "FedwireFundsCustomerCreditTransfer.Document:")
	})

	t.Run("pacs.009 missing CdtTrfTxInf", func(t *testing.T) {
		var tx pacs_009_001_08.FinancialInstitutionCreditTransferV08
		err := tx.Validate()
		require.ErrorContains(t, err, "FinancialInstitutionCreditTransferV08.CdtTrfTxInf: requires at least 1 occurrence(s), found 0")
	})

	t.Run("bounded maxOccurs on AdrLine", func(t *testing.T) {
		line := pacs_008_001_08.Max70Text("123 Main St")
		addr := pacs_008_001_08.PostalAddress24{
			AdrLine: []*pacs_008_001_08.Max70Text{&line, &line, &line, &line, &line, &line, &line},
		}
		require.NoError(t, addr.Validate())

		addr.AdrLine = append(addr.AdrLine, &line)
		require.ErrorContains(t, addr.Validate(), "PostalAddress24.AdrLine: allows at most 7 occurrence(s), found 8")
	})

	t.Run("choice with array branches does not require unselected slices", func(t *testing.T) {
		seq := camt_052_001_08.Max35Text("1")
		choice := camt_052_001_08.SequenceRange1Choice{
			FrSeq: &seq,
		}
		require.NoError(t, choice.Validate())
	})
}

func TestValidate_NestedFieldPath(t *testing.T) {
	bs, err := os.ReadFile(filepath.Join("..", "testdata", "PACS008_CustomerCreditTransfer.txt"))
	require.NoError(t, err)

	var msg fedwirefunds_incoming.FedwireFundsIncoming
	require.NoError(t, xml.Unmarshal(bs, &msg))

	msg.FedwireFundsIncomingMessage.FedwireFundsCustomerCreditTransfer.Document.FIToFICstmrCdtTrf.GrpHdr.MsgId = ""
	err = msg.Validate()
	require.ErrorContains(t, err, "FedwireFundsIncoming.FedwireFundsIncomingMessage:")
	require.ErrorContains(t, err, "FIToFICustomerCreditTransferV08.GrpHdr: GroupHeader93.MsgId:")
	require.ErrorContains(t, err, "length 0 < required minLength 1")
}

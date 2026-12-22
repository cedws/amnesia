package ageplugin

import (
	"bytes"
	"io"
	"testing"

	"filippo.io/age"
	"github.com/cedws/amnesia/pkg/amnesia"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsealIdentity(t *testing.T) {
	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	x25519, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	tests := []struct {
		name      string
		identity  string
		recipient age.Recipient
	}{
		{"Hybrid", hybrid.String(), hybrid.Recipient()},
		{"X25519", x25519.String(), x25519.Recipient()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			questions := amnesia.NewQuestions()
			questions.Set(0, amnesia.Question{Question: "Animal?", Answer: "cat"})
			questions.Set(1, amnesia.Question{Question: "Food?", Answer: "pizza"})

			sealed, err := amnesia.Seal([]byte(tt.identity), questions, 2)
			require.NoError(t, err)

			answers := amnesia.NewAnswers()
			answers.Set(0, "cat")
			answers.Set(1, "pizza")

			identity, err := unsealIdentity(sealed, answers)
			require.NoError(t, err)

			var encrypted bytes.Buffer
			w, err := age.Encrypt(&encrypted, tt.recipient)
			require.NoError(t, err)
			_, err = w.Write([]byte("secret"))
			require.NoError(t, err)
			require.NoError(t, w.Close())

			r, err := age.Decrypt(&encrypted, identity)
			require.NoError(t, err)
			decrypted, err := io.ReadAll(r)
			require.NoError(t, err)
			assert.Equal(t, "secret", string(decrypted))

			answers.Set(1, "pasta")
			_, err = unsealIdentity(sealed, answers)
			assert.Error(t, err)
		})
	}
}

func TestSupported(t *testing.T) {
	assert.True(t, supported([]*age.Stanza{{Type: "mlkem768x25519"}}))
	assert.True(t, supported([]*age.Stanza{{Type: "ssh-ed25519"}, {Type: "X25519"}}))
	assert.False(t, supported([]*age.Stanza{{Type: "scrypt"}}))
}

func TestFormatPrompt(t *testing.T) {
	assert.Equal(t, "amnesia (1/2): First pet:", formatPrompt(1, 2, "First pet"))
	assert.Equal(t, "amnesia (2/2): First pet?", formatPrompt(2, 2, " First\npet? "))
	assert.Equal(t, "amnesia (1/3, blank to skip): First pet?", formatPrompt(1, 3, "First pet?"))
}

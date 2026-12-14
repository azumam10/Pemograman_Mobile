package models

import (
	"strconv"

	"desaku/app/support"
)

func itoa(i int) string { return strconv.Itoa(i) }

// RecipientMasked = tujuan yang disamarkan untuk tampilan admin (nomor/email warga tidak ditampilkan utuh).
func (d Delivery) RecipientMasked() string { return support.MaskRecipient(d.Channel, d.Recipient) }

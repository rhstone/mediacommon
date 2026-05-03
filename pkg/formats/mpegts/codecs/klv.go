package codecs

// KLV is a KLV codec.
// Specification: MISB ST 1402
type KLV struct {
	Synchronous bool

	// MetadataApplicationFormat is the metadata_application_format value of
	// the metadata_descriptor (ISO 13818-1 Table 2-86). See MISB ST 1402 Table
	// 4 for KLV values. Zero defaults to 0x0100. Ignored when Synchronous is
	// false.
	MetadataApplicationFormat uint16
}

// IsVideo implements Codec.
func (*KLV) IsVideo() bool {
	return false
}

func (*KLV) isCodec() {}

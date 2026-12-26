package domain

type validatorStruct struct {
	PacketLengthValidator bool
	QDCOUNTValidator bool
	QNAMELengthValidator bool
	QNAMEValidator bool
	PointerValidator bool
}

func NewValidator() *validatorStruct {
	var newValidator validatorStruct
	newValidator = validatorStruct{
		PacketLengthValidator: false,
		QDCOUNTValidator: false,
		QNAMELengthValidator: false,
		QNAMEValidator: false,
		PointerValidator: false,
	}
	return &newValidator
}
package response

import (
	"context"
	"net"

	"godiddy/internal/adapters/encodeName"
	"godiddy/internal/core/domain"
	"godiddy/internal/repository"
	"godiddy/internal/service"
)

func ConstructResponse(h *domain.Header, q *[]domain.Question) (*[]domain.Response, error) {
	resH := *h
	resQ := *q

	var answers []domain.Answer

	ctx := context.Background()
	records := service.RecordHelper(repository.St{}, ctx)
	var hasNXDomain bool

	for _, ques := range resQ {
		var rawData string
		var recordFound bool
		var domainExists bool
		for _, itr := range *records {
			if ques.QName == itr.Name {
				domainExists = true

				if(ques.QType == itr.Type) {
					rawData = itr.Addr
					recordFound = true
					break
				}
			}
		}

		if !domainExists {
			hasNXDomain = true
		}else if(domainExists && !recordFound){
			hasNXDomain = false //(NOERROR)
		}else{
			hasNXDomain = false //(NOERROR)
		}

		var rData net.IP
		var rdLength uint16

		switch ques.QType {
		case 28:
			rData = net.ParseIP(rawData).To16()
			rdLength = 16

		case 1:
			rData = net.ParseIP(rawData).To4()
			rdLength = 4

		case 5:
			rData = net.IP(encodeName.EncodeName(rawData))
			rdLength = uint16(len(rData))
		}

		if !recordFound {
			continue
		}

		if rData == nil {
			continue
		}

		answer := domain.Answer{
			Name:     ques.QName,
			Type:     ques.QType,
			Class:    ques.QClass,
			TTL:      300,
			RDLength: rdLength,
			RData:    rData,
		}

		answers = append(answers, answer)
	}

	if hasNXDomain {
		resH.Flags = 0x8183
	}else{
		resH.Flags = 0x8180
	}

	resH.QDCount = uint16(len(resQ))

	resH.ANCount = uint16(len(answers))
	resH.NSCount = 0
	resH.ARCount = 0

	p := domain.NewResponse(
		resH,
		resQ,
		answers,
		[]string{},
		[]string{},
	)

	res := []domain.Response{*p}

	return &res, nil
}
package alcsoap

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type reportRequest struct {
	XMLName       xml.Name
	EncodingStyle string  `xml:"soap:encodingStyle,attr"`
	Location      string  `xml:"location"`
	ReportName    string  `xml:"reportName"`
	Extension     *string `xml:"extension,omitempty"`
}

// reportValue represents either a SOAP string, an array,
// or a reference to a separately encoded SOAP object.
type reportValue struct {
	ID    string        `xml:"id,attr"`
	Href  string        `xml:"href,attr"`
	Nil   bool          `xml:"nil,attr"`
	Text  string        `xml:",chardata"`
	Items []reportValue `xml:",any"`
}

type reportResponseEnvelope struct {
	Body struct {
		RunReportResponse struct {
			Return *reportValue `xml:"runReportReturn"`
		} `xml:"runReportResponse"`

		RunReportCSVLinesResponse struct {
			Return *reportValue `xml:"runReportCsvLinesReturn"`
		} `xml:"runReportCsvLinesResponse"`

		MultiRefs []reportValue `xml:"multiRef"`

		Fault *struct {
			Code    string `xml:"faultcode"`
			Message string `xml:"faultstring"`
		} `xml:"Fault"`
	} `xml:"Body"`
}

// RunReport executes a WebCTRL report and returns its contents
// as a string. The extension selects the requested output format.
func (s ReportService) RunReport(
	location string,
	reportName string,
	extension string,
) (string, error) {

	response, err := s.executeReport(
		"runReport",
		location,
		reportName,
		&extension,
	)
	if err != nil {
		return "", err
	}

	value, err := response.resolve(
		response.Body.RunReportResponse.Return,
	)
	if err != nil {
		return "", err
	}

	return value.Text, nil
}

// RunReportCSVLines executes a WebCTRL report and returns
// the array of strings supplied by the SOAP server.
func (s ReportService) RunReportCSVLines(
	location string,
	reportName string,
) ([]string, error) {

	response, err := s.executeReport(
		"runReportCsvLines",
		location,
		reportName,
		nil,
	)
	if err != nil {
		return nil, err
	}

	value, err := response.resolve(
		response.Body.RunReportCSVLinesResponse.Return,
	)
	if err != nil {
		return nil, err
	}

	lines := make([]string, 0, len(value.Items))

	for i := range value.Items {
		item, err := response.resolve(&value.Items[i])
		if err != nil {
			return nil, fmt.Errorf("report item %d: %w", i, err)
		}

		lines = append(lines, item.Text)
	}

	return lines, nil
}

// executeReport constructs the SOAP request, executes it,
// and unmarshals the response envelope.
func (s ReportService) executeReport(
	operation string,
	location string,
	reportName string,
	extension *string,
) (*reportResponseEnvelope, error) {

	request := alcEnvelope{
		XMLNsSoap: "http://schemas.xmlsoap.org/soap/envelope/",
		XMLNsAlc:  "http://soap.core.green.controlj.com",
		Body: alcBody{
			Payload: reportRequest{
				XMLName: xml.Name{
					Local: "alcsoap:" + operation,
				},
				EncodingStyle: "http://schemas.xmlsoap.org/soap/encoding/",
				Location:      location,
				ReportName:    reportName,
				Extension:     extension,
			},
		},
	}

	data, err := xml.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal report request: %w", err)
	}

	body, err := callWithSOAPAction(
		s.parent.httpClient,
		s.Endpoint,
		s.User,
		s.password,
		xmlheader+string(data),
		`""`,
	)
	if err != nil {
		return nil, err
	}

	response := new(reportResponseEnvelope)

	if err := xml.Unmarshal(body, response); err != nil {
		return nil, fmt.Errorf("unable to unmarshal report response: %w", err)
	}

	if response.Body.Fault != nil {
		return nil, fmt.Errorf(
			"SOAP fault %s: %s",
			response.Body.Fault.Code,
			response.Body.Fault.Message,
		)
	}

	return response, nil
}

// resolve follows SOAP multiRef references until it encounters
// the actual encoded value.
func (r *reportResponseEnvelope) resolve(
	value *reportValue,
) (*reportValue, error) {

	if value == nil {
		return nil, fmt.Errorf("missing report return value")
	}

	visited := make(map[string]bool)

	for value.Href != "" {
		id := strings.TrimPrefix(value.Href, "#")

		if visited[id] {
			return nil, fmt.Errorf("circular SOAP reference: %s", id)
		}

		visited[id] = true

		var target *reportValue

		for i := range r.Body.MultiRefs {
			if r.Body.MultiRefs[i].ID == id {
				target = &r.Body.MultiRefs[i]
				break
			}
		}

		if target == nil {
			return nil, fmt.Errorf("unresolved SOAP reference: %s", id)
		}

		value = target
	}

	if value.Nil {
		return nil, fmt.Errorf("report returned a null value")
	}

	return value, nil
}

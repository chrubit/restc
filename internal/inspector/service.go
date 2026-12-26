// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

func serviceSubject() Subject {
	return Subject{Name: "service", Record: serviceRecord, Names: serviceNames, Find: findService}
}

type kindCounts struct {
	Resources  int `json:"resources"`
	Endpoints  int `json:"endpoints"`
	Security   int `json:"security"`
	Errors     int `json:"errors"`
	Middleware int `json:"middleware"`
	Messages   int `json:"messages"`
	Unions     int `json:"unions"`
	Enums      int `json:"enums"`
	Validators int `json:"validators"`
}

type serviceDetail struct {
	Name         string     `json:"name"`
	Title        string     `json:"title"`
	Version      string     `json:"version"`
	Restc        string     `json:"restc"`
	Host         string     `json:"host"`
	Base         string     `json:"base"`
	ErrorBaseURI string     `json:"error_base_uri"`
	Counts       kindCounts `json:"counts"`
	Doc          string     `json:"doc"`
}

func serviceRecord(index *Index) Detail {
	checked := index.model
	return serviceDetail{
		Name:         checked.Service.Name,
		Title:        checked.Service.Title,
		Version:      checked.Service.Version,
		Restc:        checked.Restc,
		Host:         checked.Service.Host,
		Base:         checked.Service.Base,
		ErrorBaseURI: checked.Service.ErrorBaseURI,
		Counts: kindCounts{
			Resources:  len(checked.Resources),
			Endpoints:  len(index.endpoints),
			Security:   len(checked.Security),
			Errors:     len(checked.Errors),
			Middleware: len(checked.Middlewares),
			Messages:   len(checked.Messages),
			Unions:     len(checked.Unions),
			Enums:      len(checked.Enums),
			Validators: len(index.validatorNames()),
		},
		Doc: checked.Service.Doc,
	}
}

func serviceNames(index *Index) []string { return []string{index.model.Service.Name} }

func findService(index *Index, _ string) Detail { return serviceRecord(index) }

func (detail serviceDetail) ID() string { return detail.Name }

func (detail serviceDetail) Blocks(docs bool) []Block {
	labels := []Label{
		{"Service", detail.Name},
		{"Title", detail.Title},
		{"Version", detail.Version},
		{"Restc", detail.Restc},
		{"Host", detail.Host},
		{"Base", detail.Base},
		{"Error base URI", detail.ErrorBaseURI},
	}
	counts := detail.Counts
	return []Block{
		{Labels: docLabels(labels, docs, detail.Doc)},
		{Title: "Counts", Labels: []Label{
			{"Resources", count(counts.Resources)},
			{"Endpoints", count(counts.Endpoints)},
			{"Security", count(counts.Security)},
			{"Errors", count(counts.Errors)},
			{"Middleware", count(counts.Middleware)},
			{"Messages", count(counts.Messages)},
			{"Unions", count(counts.Unions)},
			{"Enums", count(counts.Enums)},
			{"Validators", count(counts.Validators)},
		}},
	}
}

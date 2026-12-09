package record

import "encoding/json/jsontext"

// The shared entity kinds. Their schemas are in schema/ and their field rules
// are in docs/protocol.md. Typed values keep unknown members in Extra and use
// pointer members wherever a zero value is meaningful.
const (
	KindObservation = "observation"
	KindHost        = "host"
	KindService     = "service"
	KindComponent   = "component"
)

// Severity is a shared observation severity.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Protocol is a shared transport protocol.
type Protocol string

const (
	ProtocolTCP Protocol = "tcp"
	ProtocolUDP Protocol = "udp"
)

// HostType is the role a host plays in a scan.
type HostType string

const (
	HostServer        HostType = "server"
	HostWorkstation   HostType = "workstation"
	HostNetworkDevice HostType = "network-device"
	HostPrinter       HostType = "printer"
	HostMobile        HostType = "mobile"
	HostEmbedded      HostType = "embedded"
	HostOther         HostType = "other"
)

// ComponentType is the part of a host a component describes.
type ComponentType string

const (
	ComponentOS       ComponentType = "os"
	ComponentHardware ComponentType = "hardware"
	ComponentSoftware ComponentType = "software"
)

// Observation is one scanner check that fired on one target.
type Observation struct {
	Kind          string                    `json:"kind"`
	SchemaVersion int                       `json:"schema_version,omitzero"`
	Scanner       string                    `json:"scanner"`
	CheckID       string                    `json:"check_id"`
	Title         string                    `json:"title"`
	Target        ObservationTarget         `json:"target"`
	Severity      Severity                  `json:"severity,omitzero"`
	CVE           []string                  `json:"cve,omitzero"`
	CWE           []string                  `json:"cwe,omitzero"`
	CVSS          *CVSS                     `json:"cvss,omitzero"`
	Product       *ObservationProduct       `json:"product,omitzero"`
	Evidence      string                    `json:"evidence,omitzero"`
	ObservedAt    string                    `json:"observed_at,omitzero"`
	Extra         map[string]jsontext.Value `json:",embed"`
}

func (Observation) RecordKind() string       { return KindObservation }
func (Observation) RecordSchemaVersion() int { return 1 }

// ObservationTarget is where a check fired.
type ObservationTarget struct {
	Host     string                    `json:"host"`
	IP       string                    `json:"ip,omitzero"`
	Port     int                       `json:"port,omitzero"`
	Protocol Protocol                  `json:"protocol,omitzero"`
	URL      string                    `json:"url,omitzero"`
	Extra    map[string]jsontext.Value `json:",embed"`
}

// CVSS is the score a scanner assigned to an observation.
type CVSS struct {
	Score  *float64                  `json:"score,omitzero"`
	Vector string                    `json:"vector,omitzero"`
	Extra  map[string]jsontext.Value `json:",embed"`
}

// ObservationProduct is the product a scanner claim names, when it names one.
type ObservationProduct struct {
	Name         string                    `json:"name,omitzero"`
	CPE          string                    `json:"cpe,omitzero"`
	Version      string                    `json:"version,omitzero"`
	FixedVersion string                    `json:"fixed_version,omitzero"`
	Extra        map[string]jsontext.Value `json:",embed"`
}

// Host is one host as a scanner saw it.
type Host struct {
	Kind          string                    `json:"kind"`
	SchemaVersion int                       `json:"schema_version,omitzero"`
	Hostname      string                    `json:"hostname,omitzero"`
	Aliases       []string                  `json:"aliases,omitzero"`
	IPs           []string                  `json:"ips,omitzero"`
	MACs          []string                  `json:"macs,omitzero"`
	Type          HostType                  `json:"type,omitzero"`
	Scanner       string                    `json:"scanner,omitzero"`
	ObservedAt    string                    `json:"observed_at,omitzero"`
	Extra         map[string]jsontext.Value `json:",embed"`
}

func (Host) RecordKind() string       { return KindHost }
func (Host) RecordSchemaVersion() int { return 1 }

// Service is one service a scanner found on a host.
type Service struct {
	Kind          string                    `json:"kind"`
	SchemaVersion int                       `json:"schema_version,omitzero"`
	Hostname      string                    `json:"hostname,omitzero"`
	IP            string                    `json:"ip,omitzero"`
	Port          int                       `json:"port"`
	Protocol      Protocol                  `json:"protocol"`
	Name          string                    `json:"name,omitzero"`
	Product       string                    `json:"product,omitzero"`
	Version       string                    `json:"version,omitzero"`
	Scanner       string                    `json:"scanner,omitzero"`
	ObservedAt    string                    `json:"observed_at,omitzero"`
	Extra         map[string]jsontext.Value `json:",embed"`
}

func (Service) RecordKind() string       { return KindService }
func (Service) RecordSchemaVersion() int { return 1 }

// Component is one operating system, hardware device or piece of software a
// scanner found on a host. A device is represented as hardware.
type Component struct {
	Kind          string                    `json:"kind"`
	SchemaVersion int                       `json:"schema_version,omitzero"`
	Type          ComponentType             `json:"type"`
	Hostname      string                    `json:"hostname,omitzero"`
	IP            string                    `json:"ip,omitzero"`
	Manufacturer  string                    `json:"manufacturer,omitzero"`
	Model         string                    `json:"model,omitzero"`
	Virtual       *bool                     `json:"virtual,omitzero"`
	Product       string                    `json:"product,omitzero"`
	Version       string                    `json:"version,omitzero"`
	Edition       string                    `json:"edition,omitzero"`
	Build         string                    `json:"build,omitzero"`
	CPE           string                    `json:"cpe,omitzero"`
	ProductID     string                    `json:"product_id,omitzero"`
	Release       string                    `json:"release,omitzero"`
	Backported    *bool                     `json:"backported,omitzero"`
	Path          string                    `json:"path,omitzero"`
	Port          int                       `json:"port,omitzero"`
	Protocol      Protocol                  `json:"protocol,omitzero"`
	Package       *Package                  `json:"package,omitzero"`
	Detected      string                    `json:"detected,omitzero"`
	Candidates    []string                  `json:"candidates,omitzero"`
	Confidence    *int                      `json:"confidence,omitzero"`
	Scanner       string                    `json:"scanner,omitzero"`
	ObservedAt    string                    `json:"observed_at,omitzero"`
	Extra         map[string]jsontext.Value `json:",embed"`
}

func (Component) RecordKind() string       { return KindComponent }
func (Component) RecordSchemaVersion() int { return 1 }

// Package identifies the package manager and architecture of a software
// component.
type Package struct {
	Manager      string                    `json:"manager"`
	Architecture string                    `json:"architecture,omitzero"`
	Extra        map[string]jsontext.Value `json:",embed"`
}

package instance

import (
	"encoding/json"
	"time"
)

// FileScanResult is DataElement.FileScanResult.
type FileScanResult string

// Values of FileScanResult.
const (
	FileScanNotApplicable FileScanResult = "NotApplicable"
	FileScanPending       FileScanResult = "Pending"
	FileScanClean         FileScanResult = "Clean"
	FileScanInfected      FileScanResult = "Infected"
)

// DataElement is the metadata of one stored data item (form data, attachment, generated PDF). The content
// itself is fetched and replaced through Storage's data endpoints.
type DataElement struct {
	Extra               map[string]json.RawMessage `json:"-"`
	Created             *time.Time                 `json:"created,omitempty"`
	LastChanged         *time.Time                 `json:"lastChanged,omitempty"`
	SelfLinks           *ResourceLinks             `json:"selfLinks,omitempty"`
	DeleteStatus        *DeleteStatus              `json:"deleteStatus,omitempty"`
	Refs                []string                   `json:"refs,omitempty"`
	Tags                []string                   `json:"tags,omitempty"`
	UserDefinedMetadata []KeyValueEntry            `json:"userDefinedMetadata,omitempty"`
	Metadata            []KeyValueEntry            `json:"metadata,omitempty"`
	References          []Reference                `json:"references,omitempty"`
	ID                  string                     `json:"id,omitempty"`
	InstanceGUID        string                     `json:"instanceGuid,omitempty"`
	DataType            string                     `json:"dataType,omitempty"`
	Filename            string                     `json:"filename,omitempty"`
	ContentType         string                     `json:"contentType,omitempty"`
	BlobStoragePath     string                     `json:"blobStoragePath,omitempty"`
	ContentHash         string                     `json:"contentHash,omitempty"`
	// BlobVersionID identifies the stored blob version; it is the value of the ETag of the content and what
	// If-Match carries to make a replace conditional.
	BlobVersionID  string         `json:"blobVersionId,omitempty"`
	FileScanResult FileScanResult `json:"fileScanResult,omitempty"`
	CreatedBy      string         `json:"createdBy,omitempty"`
	LastChangedBy  string         `json:"lastChangedBy,omitempty"`
	Size           int64          `json:"size"`
	Locked         bool           `json:"locked"`
	IsRead         bool           `json:"isRead"`
}

type dataElementPlain DataElement

// UnmarshalJSON implements json.Unmarshaler. A data element without an isRead property is read, as in .NET.
func (d *DataElement) UnmarshalJSON(b []byte) error {
	plain := (*dataElementPlain)(d)
	*plain = dataElementPlain{IsRead: true}
	return unmarshalExtra(b, plain, &d.Extra)
}

// MarshalJSON implements json.Marshaler.
func (d DataElement) MarshalJSON() ([]byte, error) { return marshalExtra(dataElementPlain(d), d.Extra) }

// DeleteStatus is DataElement.DeleteStatus.
type DeleteStatus struct {
	Extra         map[string]json.RawMessage `json:"-"`
	HardDeleted   *time.Time                 `json:"hardDeleted,omitempty"`
	IsHardDeleted bool                       `json:"isHardDeleted"`
}

type deleteStatusPlain DeleteStatus

// UnmarshalJSON implements json.Unmarshaler.
func (d *DeleteStatus) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*deleteStatusPlain)(d), &d.Extra)
}

// MarshalJSON implements json.Marshaler.
func (d DeleteStatus) MarshalJSON() ([]byte, error) {
	return marshalExtra(deleteStatusPlain(d), d.Extra)
}

// KeyValueEntry is a key and value in a data element's metadata lists.
type KeyValueEntry struct {
	Extra map[string]json.RawMessage `json:"-"`
	Key   string                     `json:"key,omitempty"`
	Value string                     `json:"value,omitempty"`
}

type keyValueEntryPlain KeyValueEntry

// UnmarshalJSON implements json.Unmarshaler.
func (k *KeyValueEntry) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*keyValueEntryPlain)(k), &k.Extra)
}

// MarshalJSON implements json.Marshaler.
func (k KeyValueEntry) MarshalJSON() ([]byte, error) {
	return marshalExtra(keyValueEntryPlain(k), k.Extra)
}

// ReferenceType is Reference.ValueType.
type ReferenceType string

// RelationType is Reference.Relation.
type RelationType string

// Values of ReferenceType and RelationType.
const (
	ReferenceTypeDataElement ReferenceType = "DataElement"
	ReferenceTypeTask        ReferenceType = "Task"
	RelationGeneratedFrom    RelationType  = "GeneratedFrom"
)

// Reference says what a data element was generated from: a data element id or a task id.
type Reference struct {
	Extra     map[string]json.RawMessage `json:"-"`
	Value     string                     `json:"value,omitempty"`
	Relation  RelationType               `json:"relation,omitempty"`
	ValueType ReferenceType              `json:"valueType,omitempty"`
}

type referencePlain Reference

// UnmarshalJSON implements json.Unmarshaler.
func (r *Reference) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*referencePlain)(r), &r.Extra)
}

// MarshalJSON implements json.Marshaler.
func (r Reference) MarshalJSON() ([]byte, error) { return marshalExtra(referencePlain(r), r.Extra) }

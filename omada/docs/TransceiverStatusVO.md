# TransceiverStatusVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsHistoricalData** | Pointer to **bool** | Indicates whether the transceiver status data is historical data. | [optional] 
**LastSeen** | Pointer to **int64** | The last seen time of the optical module. | [optional] 
**Pn** | Pointer to **string** | The part number of the optical module. | [optional] 
**Sn** | Pointer to **string** | The serial number of the optical module. | [optional] 
**TransceiverType** | Pointer to **string** | The transceiver type of the optical module. | [optional] 

## Methods

### NewTransceiverStatusVO

`func NewTransceiverStatusVO() *TransceiverStatusVO`

NewTransceiverStatusVO instantiates a new TransceiverStatusVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransceiverStatusVOWithDefaults

`func NewTransceiverStatusVOWithDefaults() *TransceiverStatusVO`

NewTransceiverStatusVOWithDefaults instantiates a new TransceiverStatusVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsHistoricalData

`func (o *TransceiverStatusVO) GetIsHistoricalData() bool`

GetIsHistoricalData returns the IsHistoricalData field if non-nil, zero value otherwise.

### GetIsHistoricalDataOk

`func (o *TransceiverStatusVO) GetIsHistoricalDataOk() (*bool, bool)`

GetIsHistoricalDataOk returns a tuple with the IsHistoricalData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsHistoricalData

`func (o *TransceiverStatusVO) SetIsHistoricalData(v bool)`

SetIsHistoricalData sets IsHistoricalData field to given value.

### HasIsHistoricalData

`func (o *TransceiverStatusVO) HasIsHistoricalData() bool`

HasIsHistoricalData returns a boolean if a field has been set.

### GetLastSeen

`func (o *TransceiverStatusVO) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *TransceiverStatusVO) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *TransceiverStatusVO) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *TransceiverStatusVO) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetPn

`func (o *TransceiverStatusVO) GetPn() string`

GetPn returns the Pn field if non-nil, zero value otherwise.

### GetPnOk

`func (o *TransceiverStatusVO) GetPnOk() (*string, bool)`

GetPnOk returns a tuple with the Pn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPn

`func (o *TransceiverStatusVO) SetPn(v string)`

SetPn sets Pn field to given value.

### HasPn

`func (o *TransceiverStatusVO) HasPn() bool`

HasPn returns a boolean if a field has been set.

### GetSn

`func (o *TransceiverStatusVO) GetSn() string`

GetSn returns the Sn field if non-nil, zero value otherwise.

### GetSnOk

`func (o *TransceiverStatusVO) GetSnOk() (*string, bool)`

GetSnOk returns a tuple with the Sn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSn

`func (o *TransceiverStatusVO) SetSn(v string)`

SetSn sets Sn field to given value.

### HasSn

`func (o *TransceiverStatusVO) HasSn() bool`

HasSn returns a boolean if a field has been set.

### GetTransceiverType

`func (o *TransceiverStatusVO) GetTransceiverType() string`

GetTransceiverType returns the TransceiverType field if non-nil, zero value otherwise.

### GetTransceiverTypeOk

`func (o *TransceiverStatusVO) GetTransceiverTypeOk() (*string, bool)`

GetTransceiverTypeOk returns a tuple with the TransceiverType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransceiverType

`func (o *TransceiverStatusVO) SetTransceiverType(v string)`

SetTransceiverType sets TransceiverType field to given value.

### HasTransceiverType

`func (o *TransceiverStatusVO) HasTransceiverType() bool`

HasTransceiverType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



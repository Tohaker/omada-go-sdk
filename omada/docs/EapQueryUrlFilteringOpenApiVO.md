# EapQueryUrlFilteringOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the URL filtering rule. | [optional] 
**Index** | Pointer to **int32** | Index of the URL filtering rule. | [optional] 
**Mode** | Pointer to **int32** | URL filtering mode. EAP supports URL mode. | [optional] 
**Name** | Pointer to **string** | Name of the URL filtering rule. | [optional] 
**Policy** | Pointer to **int32** | Policy: 0 means drop; 1 means allow. | [optional] 
**SourceIds** | Pointer to **[]string** | SSID IDs associated with the URL filtering rule. | [optional] 
**SourceType** | Pointer to **int32** | Source type. For EAP, 2 means SSID. | [optional] 
**Status** | Pointer to **bool** | Status of the URL filtering rule. | [optional] 
**Urls** | Pointer to **[]string** | URLs of the URL filtering rule. | [optional] 

## Methods

### NewEapQueryUrlFilteringOpenApiVO

`func NewEapQueryUrlFilteringOpenApiVO() *EapQueryUrlFilteringOpenApiVO`

NewEapQueryUrlFilteringOpenApiVO instantiates a new EapQueryUrlFilteringOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEapQueryUrlFilteringOpenApiVOWithDefaults

`func NewEapQueryUrlFilteringOpenApiVOWithDefaults() *EapQueryUrlFilteringOpenApiVO`

NewEapQueryUrlFilteringOpenApiVOWithDefaults instantiates a new EapQueryUrlFilteringOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EapQueryUrlFilteringOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EapQueryUrlFilteringOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EapQueryUrlFilteringOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIndex

`func (o *EapQueryUrlFilteringOpenApiVO) GetIndex() int32`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetIndexOk() (*int32, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *EapQueryUrlFilteringOpenApiVO) SetIndex(v int32)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *EapQueryUrlFilteringOpenApiVO) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetMode

`func (o *EapQueryUrlFilteringOpenApiVO) GetMode() int32`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetModeOk() (*int32, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *EapQueryUrlFilteringOpenApiVO) SetMode(v int32)`

SetMode sets Mode field to given value.

### HasMode

`func (o *EapQueryUrlFilteringOpenApiVO) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetName

`func (o *EapQueryUrlFilteringOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EapQueryUrlFilteringOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EapQueryUrlFilteringOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPolicy

`func (o *EapQueryUrlFilteringOpenApiVO) GetPolicy() int32`

GetPolicy returns the Policy field if non-nil, zero value otherwise.

### GetPolicyOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetPolicyOk() (*int32, bool)`

GetPolicyOk returns a tuple with the Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicy

`func (o *EapQueryUrlFilteringOpenApiVO) SetPolicy(v int32)`

SetPolicy sets Policy field to given value.

### HasPolicy

`func (o *EapQueryUrlFilteringOpenApiVO) HasPolicy() bool`

HasPolicy returns a boolean if a field has been set.

### GetSourceIds

`func (o *EapQueryUrlFilteringOpenApiVO) GetSourceIds() []string`

GetSourceIds returns the SourceIds field if non-nil, zero value otherwise.

### GetSourceIdsOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetSourceIdsOk() (*[]string, bool)`

GetSourceIdsOk returns a tuple with the SourceIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIds

`func (o *EapQueryUrlFilteringOpenApiVO) SetSourceIds(v []string)`

SetSourceIds sets SourceIds field to given value.

### HasSourceIds

`func (o *EapQueryUrlFilteringOpenApiVO) HasSourceIds() bool`

HasSourceIds returns a boolean if a field has been set.

### GetSourceType

`func (o *EapQueryUrlFilteringOpenApiVO) GetSourceType() int32`

GetSourceType returns the SourceType field if non-nil, zero value otherwise.

### GetSourceTypeOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetSourceTypeOk() (*int32, bool)`

GetSourceTypeOk returns a tuple with the SourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceType

`func (o *EapQueryUrlFilteringOpenApiVO) SetSourceType(v int32)`

SetSourceType sets SourceType field to given value.

### HasSourceType

`func (o *EapQueryUrlFilteringOpenApiVO) HasSourceType() bool`

HasSourceType returns a boolean if a field has been set.

### GetStatus

`func (o *EapQueryUrlFilteringOpenApiVO) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EapQueryUrlFilteringOpenApiVO) SetStatus(v bool)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EapQueryUrlFilteringOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetUrls

`func (o *EapQueryUrlFilteringOpenApiVO) GetUrls() []string`

GetUrls returns the Urls field if non-nil, zero value otherwise.

### GetUrlsOk

`func (o *EapQueryUrlFilteringOpenApiVO) GetUrlsOk() (*[]string, bool)`

GetUrlsOk returns a tuple with the Urls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrls

`func (o *EapQueryUrlFilteringOpenApiVO) SetUrls(v []string)`

SetUrls sets Urls field to given value.

### HasUrls

`func (o *EapQueryUrlFilteringOpenApiVO) HasUrls() bool`

HasUrls returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



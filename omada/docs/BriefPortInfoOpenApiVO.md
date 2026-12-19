# BriefPortInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Port** | Pointer to **int32** | Port | [optional] 
**StandardPort** | Pointer to [**OswStandPortVO**](OswStandPortVO.md) | Standard port | [optional] 

## Methods

### NewBriefPortInfoOpenApiVO

`func NewBriefPortInfoOpenApiVO() *BriefPortInfoOpenApiVO`

NewBriefPortInfoOpenApiVO instantiates a new BriefPortInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBriefPortInfoOpenApiVOWithDefaults

`func NewBriefPortInfoOpenApiVOWithDefaults() *BriefPortInfoOpenApiVO`

NewBriefPortInfoOpenApiVOWithDefaults instantiates a new BriefPortInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPort

`func (o *BriefPortInfoOpenApiVO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *BriefPortInfoOpenApiVO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *BriefPortInfoOpenApiVO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *BriefPortInfoOpenApiVO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetStandardPort

`func (o *BriefPortInfoOpenApiVO) GetStandardPort() OswStandPortVO`

GetStandardPort returns the StandardPort field if non-nil, zero value otherwise.

### GetStandardPortOk

`func (o *BriefPortInfoOpenApiVO) GetStandardPortOk() (*OswStandPortVO, bool)`

GetStandardPortOk returns a tuple with the StandardPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardPort

`func (o *BriefPortInfoOpenApiVO) SetStandardPort(v OswStandPortVO)`

SetStandardPort sets StandardPort field to given value.

### HasStandardPort

`func (o *BriefPortInfoOpenApiVO) HasStandardPort() bool`

HasStandardPort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



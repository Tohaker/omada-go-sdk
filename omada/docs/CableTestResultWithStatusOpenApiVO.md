# CableTestResultWithStatusOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]CableTestResultOpenApiVO**](CableTestResultOpenApiVO.md) | Test results. | [optional] 
**Status** | Pointer to **int32** | Test status.It should be a value as follows: 0:free. 1:testing. 2:test done. 3:time out. | [optional] 

## Methods

### NewCableTestResultWithStatusOpenApiVO

`func NewCableTestResultWithStatusOpenApiVO() *CableTestResultWithStatusOpenApiVO`

NewCableTestResultWithStatusOpenApiVO instantiates a new CableTestResultWithStatusOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCableTestResultWithStatusOpenApiVOWithDefaults

`func NewCableTestResultWithStatusOpenApiVOWithDefaults() *CableTestResultWithStatusOpenApiVO`

NewCableTestResultWithStatusOpenApiVOWithDefaults instantiates a new CableTestResultWithStatusOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CableTestResultWithStatusOpenApiVO) GetData() []CableTestResultOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CableTestResultWithStatusOpenApiVO) GetDataOk() (*[]CableTestResultOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CableTestResultWithStatusOpenApiVO) SetData(v []CableTestResultOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *CableTestResultWithStatusOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetStatus

`func (o *CableTestResultWithStatusOpenApiVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CableTestResultWithStatusOpenApiVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CableTestResultWithStatusOpenApiVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CableTestResultWithStatusOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



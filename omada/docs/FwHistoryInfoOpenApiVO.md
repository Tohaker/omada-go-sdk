# FwHistoryInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ModelInfos** | Pointer to [**[]FwHistoryInfoDetailOpenApiVO**](FwHistoryInfoDetailOpenApiVO.md) | All the available firmware versions to update for selected model. | [optional] 

## Methods

### NewFwHistoryInfoOpenApiVO

`func NewFwHistoryInfoOpenApiVO() *FwHistoryInfoOpenApiVO`

NewFwHistoryInfoOpenApiVO instantiates a new FwHistoryInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwHistoryInfoOpenApiVOWithDefaults

`func NewFwHistoryInfoOpenApiVOWithDefaults() *FwHistoryInfoOpenApiVO`

NewFwHistoryInfoOpenApiVOWithDefaults instantiates a new FwHistoryInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModelInfos

`func (o *FwHistoryInfoOpenApiVO) GetModelInfos() []FwHistoryInfoDetailOpenApiVO`

GetModelInfos returns the ModelInfos field if non-nil, zero value otherwise.

### GetModelInfosOk

`func (o *FwHistoryInfoOpenApiVO) GetModelInfosOk() (*[]FwHistoryInfoDetailOpenApiVO, bool)`

GetModelInfosOk returns a tuple with the ModelInfos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelInfos

`func (o *FwHistoryInfoOpenApiVO) SetModelInfos(v []FwHistoryInfoDetailOpenApiVO)`

SetModelInfos sets ModelInfos field to given value.

### HasModelInfos

`func (o *FwHistoryInfoOpenApiVO) HasModelInfos() bool`

HasModelInfos returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



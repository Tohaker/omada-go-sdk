# WanMappingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnableWanPorts** | Pointer to **[]string** | enabled wan ports | [optional] 
**WanRelation** | Pointer to [**[]WanPortMappingOpenApiVO**](WanPortMappingOpenApiVO.md) | relation wans | [optional] 

## Methods

### NewWanMappingOpenApiVO

`func NewWanMappingOpenApiVO() *WanMappingOpenApiVO`

NewWanMappingOpenApiVO instantiates a new WanMappingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWanMappingOpenApiVOWithDefaults

`func NewWanMappingOpenApiVOWithDefaults() *WanMappingOpenApiVO`

NewWanMappingOpenApiVOWithDefaults instantiates a new WanMappingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnableWanPorts

`func (o *WanMappingOpenApiVO) GetEnableWanPorts() []string`

GetEnableWanPorts returns the EnableWanPorts field if non-nil, zero value otherwise.

### GetEnableWanPortsOk

`func (o *WanMappingOpenApiVO) GetEnableWanPortsOk() (*[]string, bool)`

GetEnableWanPortsOk returns a tuple with the EnableWanPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnableWanPorts

`func (o *WanMappingOpenApiVO) SetEnableWanPorts(v []string)`

SetEnableWanPorts sets EnableWanPorts field to given value.

### HasEnableWanPorts

`func (o *WanMappingOpenApiVO) HasEnableWanPorts() bool`

HasEnableWanPorts returns a boolean if a field has been set.

### GetWanRelation

`func (o *WanMappingOpenApiVO) GetWanRelation() []WanPortMappingOpenApiVO`

GetWanRelation returns the WanRelation field if non-nil, zero value otherwise.

### GetWanRelationOk

`func (o *WanMappingOpenApiVO) GetWanRelationOk() (*[]WanPortMappingOpenApiVO, bool)`

GetWanRelationOk returns a tuple with the WanRelation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanRelation

`func (o *WanMappingOpenApiVO) SetWanRelation(v []WanPortMappingOpenApiVO)`

SetWanRelation sets WanRelation field to given value.

### HasWanRelation

`func (o *WanMappingOpenApiVO) HasWanRelation() bool`

HasWanRelation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# LanMappingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LanRelation** | Pointer to [**[]LanPortMappingOpenApiVO**](LanPortMappingOpenApiVO.md) | Mapping relations of LAN ports between the current gateway model and the target gateway model. | [optional] 

## Methods

### NewLanMappingOpenApiVO

`func NewLanMappingOpenApiVO() *LanMappingOpenApiVO`

NewLanMappingOpenApiVO instantiates a new LanMappingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLanMappingOpenApiVOWithDefaults

`func NewLanMappingOpenApiVOWithDefaults() *LanMappingOpenApiVO`

NewLanMappingOpenApiVOWithDefaults instantiates a new LanMappingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLanRelation

`func (o *LanMappingOpenApiVO) GetLanRelation() []LanPortMappingOpenApiVO`

GetLanRelation returns the LanRelation field if non-nil, zero value otherwise.

### GetLanRelationOk

`func (o *LanMappingOpenApiVO) GetLanRelationOk() (*[]LanPortMappingOpenApiVO, bool)`

GetLanRelationOk returns a tuple with the LanRelation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanRelation

`func (o *LanMappingOpenApiVO) SetLanRelation(v []LanPortMappingOpenApiVO)`

SetLanRelation sets LanRelation field to given value.

### HasLanRelation

`func (o *LanMappingOpenApiVO) HasLanRelation() bool`

HasLanRelation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



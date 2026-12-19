# NetworkMappingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DestModel** | Pointer to **int32** | Model ID of the target gateway model. | [optional] 
**LanMapping** | Pointer to [**LanMappingOpenApiVO**](LanMappingOpenApiVO.md) | LAN port mapping between the current gateway model and the target gateway model. | [optional] 
**WanMapping** | Pointer to [**WanMappingOpenApiVO**](WanMappingOpenApiVO.md) | WAN port mapping between the current gateway model and the target gateway model. | [optional] 
**WanNum** | Pointer to **int32** | Number of WAN ports. Only valid when the target gateway model is universal. | [optional] 

## Methods

### NewNetworkMappingOpenApiVO

`func NewNetworkMappingOpenApiVO() *NetworkMappingOpenApiVO`

NewNetworkMappingOpenApiVO instantiates a new NetworkMappingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkMappingOpenApiVOWithDefaults

`func NewNetworkMappingOpenApiVOWithDefaults() *NetworkMappingOpenApiVO`

NewNetworkMappingOpenApiVOWithDefaults instantiates a new NetworkMappingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestModel

`func (o *NetworkMappingOpenApiVO) GetDestModel() int32`

GetDestModel returns the DestModel field if non-nil, zero value otherwise.

### GetDestModelOk

`func (o *NetworkMappingOpenApiVO) GetDestModelOk() (*int32, bool)`

GetDestModelOk returns a tuple with the DestModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestModel

`func (o *NetworkMappingOpenApiVO) SetDestModel(v int32)`

SetDestModel sets DestModel field to given value.

### HasDestModel

`func (o *NetworkMappingOpenApiVO) HasDestModel() bool`

HasDestModel returns a boolean if a field has been set.

### GetLanMapping

`func (o *NetworkMappingOpenApiVO) GetLanMapping() LanMappingOpenApiVO`

GetLanMapping returns the LanMapping field if non-nil, zero value otherwise.

### GetLanMappingOk

`func (o *NetworkMappingOpenApiVO) GetLanMappingOk() (*LanMappingOpenApiVO, bool)`

GetLanMappingOk returns a tuple with the LanMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanMapping

`func (o *NetworkMappingOpenApiVO) SetLanMapping(v LanMappingOpenApiVO)`

SetLanMapping sets LanMapping field to given value.

### HasLanMapping

`func (o *NetworkMappingOpenApiVO) HasLanMapping() bool`

HasLanMapping returns a boolean if a field has been set.

### GetWanMapping

`func (o *NetworkMappingOpenApiVO) GetWanMapping() WanMappingOpenApiVO`

GetWanMapping returns the WanMapping field if non-nil, zero value otherwise.

### GetWanMappingOk

`func (o *NetworkMappingOpenApiVO) GetWanMappingOk() (*WanMappingOpenApiVO, bool)`

GetWanMappingOk returns a tuple with the WanMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanMapping

`func (o *NetworkMappingOpenApiVO) SetWanMapping(v WanMappingOpenApiVO)`

SetWanMapping sets WanMapping field to given value.

### HasWanMapping

`func (o *NetworkMappingOpenApiVO) HasWanMapping() bool`

HasWanMapping returns a boolean if a field has been set.

### GetWanNum

`func (o *NetworkMappingOpenApiVO) GetWanNum() int32`

GetWanNum returns the WanNum field if non-nil, zero value otherwise.

### GetWanNumOk

`func (o *NetworkMappingOpenApiVO) GetWanNumOk() (*int32, bool)`

GetWanNumOk returns a tuple with the WanNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanNum

`func (o *NetworkMappingOpenApiVO) SetWanNum(v int32)`

SetWanNum sets WanNum field to given value.

### HasWanNum

`func (o *NetworkMappingOpenApiVO) HasWanNum() bool`

HasWanNum returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



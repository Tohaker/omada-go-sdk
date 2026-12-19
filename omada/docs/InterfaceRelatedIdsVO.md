# InterfaceRelatedIdsVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InterfaceId** | **int32** | Interface ID of the switch. Required. | 
**LoopbackInterfaceId** | Pointer to **string** | Loopback interface ID. Required when networkId is empty. | [optional] 
**NetworkId** | Pointer to **string** | LAN network ID bound to the VLAN interface. Required when loopbackInterfaceId is empty. | [optional] 

## Methods

### NewInterfaceRelatedIdsVO

`func NewInterfaceRelatedIdsVO(interfaceId int32, ) *InterfaceRelatedIdsVO`

NewInterfaceRelatedIdsVO instantiates a new InterfaceRelatedIdsVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInterfaceRelatedIdsVOWithDefaults

`func NewInterfaceRelatedIdsVOWithDefaults() *InterfaceRelatedIdsVO`

NewInterfaceRelatedIdsVOWithDefaults instantiates a new InterfaceRelatedIdsVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterfaceId

`func (o *InterfaceRelatedIdsVO) GetInterfaceId() int32`

GetInterfaceId returns the InterfaceId field if non-nil, zero value otherwise.

### GetInterfaceIdOk

`func (o *InterfaceRelatedIdsVO) GetInterfaceIdOk() (*int32, bool)`

GetInterfaceIdOk returns a tuple with the InterfaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceId

`func (o *InterfaceRelatedIdsVO) SetInterfaceId(v int32)`

SetInterfaceId sets InterfaceId field to given value.


### GetLoopbackInterfaceId

`func (o *InterfaceRelatedIdsVO) GetLoopbackInterfaceId() string`

GetLoopbackInterfaceId returns the LoopbackInterfaceId field if non-nil, zero value otherwise.

### GetLoopbackInterfaceIdOk

`func (o *InterfaceRelatedIdsVO) GetLoopbackInterfaceIdOk() (*string, bool)`

GetLoopbackInterfaceIdOk returns a tuple with the LoopbackInterfaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoopbackInterfaceId

`func (o *InterfaceRelatedIdsVO) SetLoopbackInterfaceId(v string)`

SetLoopbackInterfaceId sets LoopbackInterfaceId field to given value.

### HasLoopbackInterfaceId

`func (o *InterfaceRelatedIdsVO) HasLoopbackInterfaceId() bool`

HasLoopbackInterfaceId returns a boolean if a field has been set.

### GetNetworkId

`func (o *InterfaceRelatedIdsVO) GetNetworkId() string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *InterfaceRelatedIdsVO) GetNetworkIdOk() (*string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *InterfaceRelatedIdsVO) SetNetworkId(v string)`

SetNetworkId sets NetworkId field to given value.

### HasNetworkId

`func (o *InterfaceRelatedIdsVO) HasNetworkId() bool`

HasNetworkId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



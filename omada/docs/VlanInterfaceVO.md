# VlanInterfaceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VlanId** | Pointer to **int32** | Vlan ID | [optional] 
**VlanInterfaceId** | Pointer to **string** | Vlan interface ID | [optional] 
**VlanInterfaceName** | Pointer to **string** | Vlan interface name | [optional] 
**VrfId** | Pointer to **string** | VRF ID | [optional] 

## Methods

### NewVlanInterfaceVO

`func NewVlanInterfaceVO() *VlanInterfaceVO`

NewVlanInterfaceVO instantiates a new VlanInterfaceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVlanInterfaceVOWithDefaults

`func NewVlanInterfaceVOWithDefaults() *VlanInterfaceVO`

NewVlanInterfaceVOWithDefaults instantiates a new VlanInterfaceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVlanId

`func (o *VlanInterfaceVO) GetVlanId() int32`

GetVlanId returns the VlanId field if non-nil, zero value otherwise.

### GetVlanIdOk

`func (o *VlanInterfaceVO) GetVlanIdOk() (*int32, bool)`

GetVlanIdOk returns a tuple with the VlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanId

`func (o *VlanInterfaceVO) SetVlanId(v int32)`

SetVlanId sets VlanId field to given value.

### HasVlanId

`func (o *VlanInterfaceVO) HasVlanId() bool`

HasVlanId returns a boolean if a field has been set.

### GetVlanInterfaceId

`func (o *VlanInterfaceVO) GetVlanInterfaceId() string`

GetVlanInterfaceId returns the VlanInterfaceId field if non-nil, zero value otherwise.

### GetVlanInterfaceIdOk

`func (o *VlanInterfaceVO) GetVlanInterfaceIdOk() (*string, bool)`

GetVlanInterfaceIdOk returns a tuple with the VlanInterfaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanInterfaceId

`func (o *VlanInterfaceVO) SetVlanInterfaceId(v string)`

SetVlanInterfaceId sets VlanInterfaceId field to given value.

### HasVlanInterfaceId

`func (o *VlanInterfaceVO) HasVlanInterfaceId() bool`

HasVlanInterfaceId returns a boolean if a field has been set.

### GetVlanInterfaceName

`func (o *VlanInterfaceVO) GetVlanInterfaceName() string`

GetVlanInterfaceName returns the VlanInterfaceName field if non-nil, zero value otherwise.

### GetVlanInterfaceNameOk

`func (o *VlanInterfaceVO) GetVlanInterfaceNameOk() (*string, bool)`

GetVlanInterfaceNameOk returns a tuple with the VlanInterfaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanInterfaceName

`func (o *VlanInterfaceVO) SetVlanInterfaceName(v string)`

SetVlanInterfaceName sets VlanInterfaceName field to given value.

### HasVlanInterfaceName

`func (o *VlanInterfaceVO) HasVlanInterfaceName() bool`

HasVlanInterfaceName returns a boolean if a field has been set.

### GetVrfId

`func (o *VlanInterfaceVO) GetVrfId() string`

GetVrfId returns the VrfId field if non-nil, zero value otherwise.

### GetVrfIdOk

`func (o *VlanInterfaceVO) GetVrfIdOk() (*string, bool)`

GetVrfIdOk returns a tuple with the VrfId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVrfId

`func (o *VlanInterfaceVO) SetVrfId(v string)`

SetVrfId sets VrfId field to given value.

### HasVrfId

`func (o *VlanInterfaceVO) HasVrfId() bool`

HasVrfId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



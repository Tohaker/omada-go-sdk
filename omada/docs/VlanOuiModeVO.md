# VlanOuiModeVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NetworkName** | Pointer to **string** | The name of the network. | [optional] 
**OuiProfileId** | **string** | The ID of the OUI profile used by the rule. | 
**OuiProfileName** | Pointer to **string** | The name of the OUI profile used by the rule. | [optional] 
**Priority** | **int32** | The priority of the OUI-based VLAN. It should be within the range of 0-7. | 
**VlanId** | **int32** | The VLAN ID of the rule. It should be within the range of 1-4094. | 

## Methods

### NewVlanOuiModeVO

`func NewVlanOuiModeVO(ouiProfileId string, priority int32, vlanId int32, ) *VlanOuiModeVO`

NewVlanOuiModeVO instantiates a new VlanOuiModeVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVlanOuiModeVOWithDefaults

`func NewVlanOuiModeVOWithDefaults() *VlanOuiModeVO`

NewVlanOuiModeVOWithDefaults instantiates a new VlanOuiModeVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNetworkName

`func (o *VlanOuiModeVO) GetNetworkName() string`

GetNetworkName returns the NetworkName field if non-nil, zero value otherwise.

### GetNetworkNameOk

`func (o *VlanOuiModeVO) GetNetworkNameOk() (*string, bool)`

GetNetworkNameOk returns a tuple with the NetworkName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkName

`func (o *VlanOuiModeVO) SetNetworkName(v string)`

SetNetworkName sets NetworkName field to given value.

### HasNetworkName

`func (o *VlanOuiModeVO) HasNetworkName() bool`

HasNetworkName returns a boolean if a field has been set.

### GetOuiProfileId

`func (o *VlanOuiModeVO) GetOuiProfileId() string`

GetOuiProfileId returns the OuiProfileId field if non-nil, zero value otherwise.

### GetOuiProfileIdOk

`func (o *VlanOuiModeVO) GetOuiProfileIdOk() (*string, bool)`

GetOuiProfileIdOk returns a tuple with the OuiProfileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOuiProfileId

`func (o *VlanOuiModeVO) SetOuiProfileId(v string)`

SetOuiProfileId sets OuiProfileId field to given value.


### GetOuiProfileName

`func (o *VlanOuiModeVO) GetOuiProfileName() string`

GetOuiProfileName returns the OuiProfileName field if non-nil, zero value otherwise.

### GetOuiProfileNameOk

`func (o *VlanOuiModeVO) GetOuiProfileNameOk() (*string, bool)`

GetOuiProfileNameOk returns a tuple with the OuiProfileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOuiProfileName

`func (o *VlanOuiModeVO) SetOuiProfileName(v string)`

SetOuiProfileName sets OuiProfileName field to given value.

### HasOuiProfileName

`func (o *VlanOuiModeVO) HasOuiProfileName() bool`

HasOuiProfileName returns a boolean if a field has been set.

### GetPriority

`func (o *VlanOuiModeVO) GetPriority() int32`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *VlanOuiModeVO) GetPriorityOk() (*int32, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *VlanOuiModeVO) SetPriority(v int32)`

SetPriority sets Priority field to given value.


### GetVlanId

`func (o *VlanOuiModeVO) GetVlanId() int32`

GetVlanId returns the VlanId field if non-nil, zero value otherwise.

### GetVlanIdOk

`func (o *VlanOuiModeVO) GetVlanIdOk() (*int32, bool)`

GetVlanIdOk returns a tuple with the VlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanId

`func (o *VlanOuiModeVO) SetVlanId(v int32)`

SetVlanId sets VlanId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



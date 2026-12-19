# ApPortVlanSettingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomConfig** | Pointer to [**ApPortVlanCustomSettingOpenApiVO**](ApPortVlanCustomSettingOpenApiVO.md) | Custom port VLAN configuration. It is present only when parameter [vlanMode] is 1. | [optional] 
**SupportVlan** | Pointer to **bool** | Whether the port supports port VLAN configuration. | [optional] 
**SupportVlanByNetwork** | Pointer to **bool** | Whether VLAN can be configured by selecting a network. | [optional] 
**SupportVlanTag** | Pointer to **bool** | Whether the port supports VLAN tagged configuration. | [optional] 
**VlanMode** | Pointer to **int32** | VLAN mode. 0: Default, which means port VLAN is not enabled; 1: Custom, which means port VLAN is enabled. | [optional] 

## Methods

### NewApPortVlanSettingOpenApiVO

`func NewApPortVlanSettingOpenApiVO() *ApPortVlanSettingOpenApiVO`

NewApPortVlanSettingOpenApiVO instantiates a new ApPortVlanSettingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortVlanSettingOpenApiVOWithDefaults

`func NewApPortVlanSettingOpenApiVOWithDefaults() *ApPortVlanSettingOpenApiVO`

NewApPortVlanSettingOpenApiVOWithDefaults instantiates a new ApPortVlanSettingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomConfig

`func (o *ApPortVlanSettingOpenApiVO) GetCustomConfig() ApPortVlanCustomSettingOpenApiVO`

GetCustomConfig returns the CustomConfig field if non-nil, zero value otherwise.

### GetCustomConfigOk

`func (o *ApPortVlanSettingOpenApiVO) GetCustomConfigOk() (*ApPortVlanCustomSettingOpenApiVO, bool)`

GetCustomConfigOk returns a tuple with the CustomConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomConfig

`func (o *ApPortVlanSettingOpenApiVO) SetCustomConfig(v ApPortVlanCustomSettingOpenApiVO)`

SetCustomConfig sets CustomConfig field to given value.

### HasCustomConfig

`func (o *ApPortVlanSettingOpenApiVO) HasCustomConfig() bool`

HasCustomConfig returns a boolean if a field has been set.

### GetSupportVlan

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlan() bool`

GetSupportVlan returns the SupportVlan field if non-nil, zero value otherwise.

### GetSupportVlanOk

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlanOk() (*bool, bool)`

GetSupportVlanOk returns a tuple with the SupportVlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVlan

`func (o *ApPortVlanSettingOpenApiVO) SetSupportVlan(v bool)`

SetSupportVlan sets SupportVlan field to given value.

### HasSupportVlan

`func (o *ApPortVlanSettingOpenApiVO) HasSupportVlan() bool`

HasSupportVlan returns a boolean if a field has been set.

### GetSupportVlanByNetwork

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlanByNetwork() bool`

GetSupportVlanByNetwork returns the SupportVlanByNetwork field if non-nil, zero value otherwise.

### GetSupportVlanByNetworkOk

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlanByNetworkOk() (*bool, bool)`

GetSupportVlanByNetworkOk returns a tuple with the SupportVlanByNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVlanByNetwork

`func (o *ApPortVlanSettingOpenApiVO) SetSupportVlanByNetwork(v bool)`

SetSupportVlanByNetwork sets SupportVlanByNetwork field to given value.

### HasSupportVlanByNetwork

`func (o *ApPortVlanSettingOpenApiVO) HasSupportVlanByNetwork() bool`

HasSupportVlanByNetwork returns a boolean if a field has been set.

### GetSupportVlanTag

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlanTag() bool`

GetSupportVlanTag returns the SupportVlanTag field if non-nil, zero value otherwise.

### GetSupportVlanTagOk

`func (o *ApPortVlanSettingOpenApiVO) GetSupportVlanTagOk() (*bool, bool)`

GetSupportVlanTagOk returns a tuple with the SupportVlanTag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportVlanTag

`func (o *ApPortVlanSettingOpenApiVO) SetSupportVlanTag(v bool)`

SetSupportVlanTag sets SupportVlanTag field to given value.

### HasSupportVlanTag

`func (o *ApPortVlanSettingOpenApiVO) HasSupportVlanTag() bool`

HasSupportVlanTag returns a boolean if a field has been set.

### GetVlanMode

`func (o *ApPortVlanSettingOpenApiVO) GetVlanMode() int32`

GetVlanMode returns the VlanMode field if non-nil, zero value otherwise.

### GetVlanModeOk

`func (o *ApPortVlanSettingOpenApiVO) GetVlanModeOk() (*int32, bool)`

GetVlanModeOk returns a tuple with the VlanMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanMode

`func (o *ApPortVlanSettingOpenApiVO) SetVlanMode(v int32)`

SetVlanMode sets VlanMode field to given value.

### HasVlanMode

`func (o *ApPortVlanSettingOpenApiVO) HasVlanMode() bool`

HasVlanMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



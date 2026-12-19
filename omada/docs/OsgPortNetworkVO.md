# OsgPortNetworkVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NativePorts** | Pointer to **[]int32** | Ports using this VLAN as the Native Network. | [optional] 
**TagPorts** | Pointer to **[]int32** | Ports using this VLAN as the Tagged Network. | [optional] 
**Vlan** | Pointer to **int32** | Current VLAN. | [optional] 

## Methods

### NewOsgPortNetworkVO

`func NewOsgPortNetworkVO() *OsgPortNetworkVO`

NewOsgPortNetworkVO instantiates a new OsgPortNetworkVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgPortNetworkVOWithDefaults

`func NewOsgPortNetworkVOWithDefaults() *OsgPortNetworkVO`

NewOsgPortNetworkVOWithDefaults instantiates a new OsgPortNetworkVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNativePorts

`func (o *OsgPortNetworkVO) GetNativePorts() []int32`

GetNativePorts returns the NativePorts field if non-nil, zero value otherwise.

### GetNativePortsOk

`func (o *OsgPortNetworkVO) GetNativePortsOk() (*[]int32, bool)`

GetNativePortsOk returns a tuple with the NativePorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativePorts

`func (o *OsgPortNetworkVO) SetNativePorts(v []int32)`

SetNativePorts sets NativePorts field to given value.

### HasNativePorts

`func (o *OsgPortNetworkVO) HasNativePorts() bool`

HasNativePorts returns a boolean if a field has been set.

### GetTagPorts

`func (o *OsgPortNetworkVO) GetTagPorts() []int32`

GetTagPorts returns the TagPorts field if non-nil, zero value otherwise.

### GetTagPortsOk

`func (o *OsgPortNetworkVO) GetTagPortsOk() (*[]int32, bool)`

GetTagPortsOk returns a tuple with the TagPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagPorts

`func (o *OsgPortNetworkVO) SetTagPorts(v []int32)`

SetTagPorts sets TagPorts field to given value.

### HasTagPorts

`func (o *OsgPortNetworkVO) HasTagPorts() bool`

HasTagPorts returns a boolean if a field has been set.

### GetVlan

`func (o *OsgPortNetworkVO) GetVlan() int32`

GetVlan returns the Vlan field if non-nil, zero value otherwise.

### GetVlanOk

`func (o *OsgPortNetworkVO) GetVlanOk() (*int32, bool)`

GetVlanOk returns a tuple with the Vlan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlan

`func (o *OsgPortNetworkVO) SetVlan(v int32)`

SetVlan sets Vlan field to given value.

### HasVlan

`func (o *OsgPortNetworkVO) HasVlan() bool`

HasVlan returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



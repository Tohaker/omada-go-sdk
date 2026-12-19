# ApVlansVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ipaddr** | Pointer to **string** | IP address. | [optional] 
**LocalVlanId** | Pointer to **int32** | Vlan ID | [optional] 
**LocalVlanNetworkId** | Pointer to **string** | Network ID | [optional] 
**Name** | Pointer to **string** | Network Name | [optional] 
**NativePorts** | Pointer to **[]string** | Native Port List | [optional] 
**TagPorts** | Pointer to **[]string** | Tag Port List | [optional] 
**UntagPorts** | Pointer to **[]string** | Untag Port List | [optional] 

## Methods

### NewApVlansVO

`func NewApVlansVO() *ApVlansVO`

NewApVlansVO instantiates a new ApVlansVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApVlansVOWithDefaults

`func NewApVlansVOWithDefaults() *ApVlansVO`

NewApVlansVOWithDefaults instantiates a new ApVlansVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpaddr

`func (o *ApVlansVO) GetIpaddr() string`

GetIpaddr returns the Ipaddr field if non-nil, zero value otherwise.

### GetIpaddrOk

`func (o *ApVlansVO) GetIpaddrOk() (*string, bool)`

GetIpaddrOk returns a tuple with the Ipaddr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpaddr

`func (o *ApVlansVO) SetIpaddr(v string)`

SetIpaddr sets Ipaddr field to given value.

### HasIpaddr

`func (o *ApVlansVO) HasIpaddr() bool`

HasIpaddr returns a boolean if a field has been set.

### GetLocalVlanId

`func (o *ApVlansVO) GetLocalVlanId() int32`

GetLocalVlanId returns the LocalVlanId field if non-nil, zero value otherwise.

### GetLocalVlanIdOk

`func (o *ApVlansVO) GetLocalVlanIdOk() (*int32, bool)`

GetLocalVlanIdOk returns a tuple with the LocalVlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalVlanId

`func (o *ApVlansVO) SetLocalVlanId(v int32)`

SetLocalVlanId sets LocalVlanId field to given value.

### HasLocalVlanId

`func (o *ApVlansVO) HasLocalVlanId() bool`

HasLocalVlanId returns a boolean if a field has been set.

### GetLocalVlanNetworkId

`func (o *ApVlansVO) GetLocalVlanNetworkId() string`

GetLocalVlanNetworkId returns the LocalVlanNetworkId field if non-nil, zero value otherwise.

### GetLocalVlanNetworkIdOk

`func (o *ApVlansVO) GetLocalVlanNetworkIdOk() (*string, bool)`

GetLocalVlanNetworkIdOk returns a tuple with the LocalVlanNetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalVlanNetworkId

`func (o *ApVlansVO) SetLocalVlanNetworkId(v string)`

SetLocalVlanNetworkId sets LocalVlanNetworkId field to given value.

### HasLocalVlanNetworkId

`func (o *ApVlansVO) HasLocalVlanNetworkId() bool`

HasLocalVlanNetworkId returns a boolean if a field has been set.

### GetName

`func (o *ApVlansVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApVlansVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApVlansVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApVlansVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetNativePorts

`func (o *ApVlansVO) GetNativePorts() []string`

GetNativePorts returns the NativePorts field if non-nil, zero value otherwise.

### GetNativePortsOk

`func (o *ApVlansVO) GetNativePortsOk() (*[]string, bool)`

GetNativePortsOk returns a tuple with the NativePorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativePorts

`func (o *ApVlansVO) SetNativePorts(v []string)`

SetNativePorts sets NativePorts field to given value.

### HasNativePorts

`func (o *ApVlansVO) HasNativePorts() bool`

HasNativePorts returns a boolean if a field has been set.

### GetTagPorts

`func (o *ApVlansVO) GetTagPorts() []string`

GetTagPorts returns the TagPorts field if non-nil, zero value otherwise.

### GetTagPortsOk

`func (o *ApVlansVO) GetTagPortsOk() (*[]string, bool)`

GetTagPortsOk returns a tuple with the TagPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagPorts

`func (o *ApVlansVO) SetTagPorts(v []string)`

SetTagPorts sets TagPorts field to given value.

### HasTagPorts

`func (o *ApVlansVO) HasTagPorts() bool`

HasTagPorts returns a boolean if a field has been set.

### GetUntagPorts

`func (o *ApVlansVO) GetUntagPorts() []string`

GetUntagPorts returns the UntagPorts field if non-nil, zero value otherwise.

### GetUntagPortsOk

`func (o *ApVlansVO) GetUntagPortsOk() (*[]string, bool)`

GetUntagPortsOk returns a tuple with the UntagPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntagPorts

`func (o *ApVlansVO) SetUntagPorts(v []string)`

SetUntagPorts sets UntagPorts field to given value.

### HasUntagPorts

`func (o *ApVlansVO) HasUntagPorts() bool`

HasUntagPorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



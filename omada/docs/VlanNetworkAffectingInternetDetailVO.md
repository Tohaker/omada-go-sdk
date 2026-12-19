# VlanNetworkAffectingInternetDetailVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AffectedGatewayPorts** | Pointer to [**OsgPortNetworkVO**](OsgPortNetworkVO.md) | Affected gateway port list. | [optional] 
**AffectedPorts** | Pointer to **[]int32** | Affected gateway port list. | [optional] 
**InternetDetailVO** | Pointer to [**CheckWanLanStatusVO**](CheckWanLanStatusVO.md) | Internet Detail. | [optional] 
**NativeVlanPorts** | Pointer to **[]int32** | Ports using this VLAN as the Native Network. | [optional] 

## Methods

### NewVlanNetworkAffectingInternetDetailVO

`func NewVlanNetworkAffectingInternetDetailVO() *VlanNetworkAffectingInternetDetailVO`

NewVlanNetworkAffectingInternetDetailVO instantiates a new VlanNetworkAffectingInternetDetailVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVlanNetworkAffectingInternetDetailVOWithDefaults

`func NewVlanNetworkAffectingInternetDetailVOWithDefaults() *VlanNetworkAffectingInternetDetailVO`

NewVlanNetworkAffectingInternetDetailVOWithDefaults instantiates a new VlanNetworkAffectingInternetDetailVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAffectedGatewayPorts

`func (o *VlanNetworkAffectingInternetDetailVO) GetAffectedGatewayPorts() OsgPortNetworkVO`

GetAffectedGatewayPorts returns the AffectedGatewayPorts field if non-nil, zero value otherwise.

### GetAffectedGatewayPortsOk

`func (o *VlanNetworkAffectingInternetDetailVO) GetAffectedGatewayPortsOk() (*OsgPortNetworkVO, bool)`

GetAffectedGatewayPortsOk returns a tuple with the AffectedGatewayPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedGatewayPorts

`func (o *VlanNetworkAffectingInternetDetailVO) SetAffectedGatewayPorts(v OsgPortNetworkVO)`

SetAffectedGatewayPorts sets AffectedGatewayPorts field to given value.

### HasAffectedGatewayPorts

`func (o *VlanNetworkAffectingInternetDetailVO) HasAffectedGatewayPorts() bool`

HasAffectedGatewayPorts returns a boolean if a field has been set.

### GetAffectedPorts

`func (o *VlanNetworkAffectingInternetDetailVO) GetAffectedPorts() []int32`

GetAffectedPorts returns the AffectedPorts field if non-nil, zero value otherwise.

### GetAffectedPortsOk

`func (o *VlanNetworkAffectingInternetDetailVO) GetAffectedPortsOk() (*[]int32, bool)`

GetAffectedPortsOk returns a tuple with the AffectedPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedPorts

`func (o *VlanNetworkAffectingInternetDetailVO) SetAffectedPorts(v []int32)`

SetAffectedPorts sets AffectedPorts field to given value.

### HasAffectedPorts

`func (o *VlanNetworkAffectingInternetDetailVO) HasAffectedPorts() bool`

HasAffectedPorts returns a boolean if a field has been set.

### GetInternetDetailVO

`func (o *VlanNetworkAffectingInternetDetailVO) GetInternetDetailVO() CheckWanLanStatusVO`

GetInternetDetailVO returns the InternetDetailVO field if non-nil, zero value otherwise.

### GetInternetDetailVOOk

`func (o *VlanNetworkAffectingInternetDetailVO) GetInternetDetailVOOk() (*CheckWanLanStatusVO, bool)`

GetInternetDetailVOOk returns a tuple with the InternetDetailVO field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternetDetailVO

`func (o *VlanNetworkAffectingInternetDetailVO) SetInternetDetailVO(v CheckWanLanStatusVO)`

SetInternetDetailVO sets InternetDetailVO field to given value.

### HasInternetDetailVO

`func (o *VlanNetworkAffectingInternetDetailVO) HasInternetDetailVO() bool`

HasInternetDetailVO returns a boolean if a field has been set.

### GetNativeVlanPorts

`func (o *VlanNetworkAffectingInternetDetailVO) GetNativeVlanPorts() []int32`

GetNativeVlanPorts returns the NativeVlanPorts field if non-nil, zero value otherwise.

### GetNativeVlanPortsOk

`func (o *VlanNetworkAffectingInternetDetailVO) GetNativeVlanPortsOk() (*[]int32, bool)`

GetNativeVlanPortsOk returns a tuple with the NativeVlanPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNativeVlanPorts

`func (o *VlanNetworkAffectingInternetDetailVO) SetNativeVlanPorts(v []int32)`

SetNativeVlanPorts sets NativeVlanPorts field to given value.

### HasNativeVlanPorts

`func (o *VlanNetworkAffectingInternetDetailVO) HasNativeVlanPorts() bool`

HasNativeVlanPorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



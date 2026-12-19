# VirtualWanConfigOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DslSetting** | Pointer to [**VirtualWanDslOpenApiVO**](VirtualWanDslOpenApiVO.md) | Virtual WAN DSL setting. | [optional] 
**Name** | **string** | Virtual WAN name should contain 1 to 128 characters. Only letters, digits and underscores are allowed. | 
**PhysicalWanId** | **string** | Physical WAN ID. Physical WAN ID can be obtained from &#39;Get internet basic info&#39; interface. Physical WAN ID. Physical WAN ID can be obtained from &#39;Get internet basic info&#39; interface. Only DSL WAN, Ethernet WAN, and SFP WAN support virtual WAN configuration. | 
**WanPortIpv4Setting** | [**VirtualWanIpv4SettingConfigOpenApiVO**](VirtualWanIpv4SettingConfigOpenApiVO.md) | Virtual WAN Ipv4 setting. | 
**WanPortMacSetting** | Pointer to [**VirtualWanMacSettingOpenApiVO**](VirtualWanMacSettingOpenApiVO.md) | Virtual WAN port MAC address settings. | [optional] 

## Methods

### NewVirtualWanConfigOpenApiVO

`func NewVirtualWanConfigOpenApiVO(name string, physicalWanId string, wanPortIpv4Setting VirtualWanIpv4SettingConfigOpenApiVO, ) *VirtualWanConfigOpenApiVO`

NewVirtualWanConfigOpenApiVO instantiates a new VirtualWanConfigOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVirtualWanConfigOpenApiVOWithDefaults

`func NewVirtualWanConfigOpenApiVOWithDefaults() *VirtualWanConfigOpenApiVO`

NewVirtualWanConfigOpenApiVOWithDefaults instantiates a new VirtualWanConfigOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDslSetting

`func (o *VirtualWanConfigOpenApiVO) GetDslSetting() VirtualWanDslOpenApiVO`

GetDslSetting returns the DslSetting field if non-nil, zero value otherwise.

### GetDslSettingOk

`func (o *VirtualWanConfigOpenApiVO) GetDslSettingOk() (*VirtualWanDslOpenApiVO, bool)`

GetDslSettingOk returns a tuple with the DslSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDslSetting

`func (o *VirtualWanConfigOpenApiVO) SetDslSetting(v VirtualWanDslOpenApiVO)`

SetDslSetting sets DslSetting field to given value.

### HasDslSetting

`func (o *VirtualWanConfigOpenApiVO) HasDslSetting() bool`

HasDslSetting returns a boolean if a field has been set.

### GetName

`func (o *VirtualWanConfigOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *VirtualWanConfigOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *VirtualWanConfigOpenApiVO) SetName(v string)`

SetName sets Name field to given value.


### GetPhysicalWanId

`func (o *VirtualWanConfigOpenApiVO) GetPhysicalWanId() string`

GetPhysicalWanId returns the PhysicalWanId field if non-nil, zero value otherwise.

### GetPhysicalWanIdOk

`func (o *VirtualWanConfigOpenApiVO) GetPhysicalWanIdOk() (*string, bool)`

GetPhysicalWanIdOk returns a tuple with the PhysicalWanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalWanId

`func (o *VirtualWanConfigOpenApiVO) SetPhysicalWanId(v string)`

SetPhysicalWanId sets PhysicalWanId field to given value.


### GetWanPortIpv4Setting

`func (o *VirtualWanConfigOpenApiVO) GetWanPortIpv4Setting() VirtualWanIpv4SettingConfigOpenApiVO`

GetWanPortIpv4Setting returns the WanPortIpv4Setting field if non-nil, zero value otherwise.

### GetWanPortIpv4SettingOk

`func (o *VirtualWanConfigOpenApiVO) GetWanPortIpv4SettingOk() (*VirtualWanIpv4SettingConfigOpenApiVO, bool)`

GetWanPortIpv4SettingOk returns a tuple with the WanPortIpv4Setting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanPortIpv4Setting

`func (o *VirtualWanConfigOpenApiVO) SetWanPortIpv4Setting(v VirtualWanIpv4SettingConfigOpenApiVO)`

SetWanPortIpv4Setting sets WanPortIpv4Setting field to given value.


### GetWanPortMacSetting

`func (o *VirtualWanConfigOpenApiVO) GetWanPortMacSetting() VirtualWanMacSettingOpenApiVO`

GetWanPortMacSetting returns the WanPortMacSetting field if non-nil, zero value otherwise.

### GetWanPortMacSettingOk

`func (o *VirtualWanConfigOpenApiVO) GetWanPortMacSettingOk() (*VirtualWanMacSettingOpenApiVO, bool)`

GetWanPortMacSettingOk returns a tuple with the WanPortMacSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWanPortMacSetting

`func (o *VirtualWanConfigOpenApiVO) SetWanPortMacSetting(v VirtualWanMacSettingOpenApiVO)`

SetWanPortMacSetting sets WanPortMacSetting field to given value.

### HasWanPortMacSetting

`func (o *VirtualWanConfigOpenApiVO) HasWanPortMacSetting() bool`

HasWanPortMacSetting returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



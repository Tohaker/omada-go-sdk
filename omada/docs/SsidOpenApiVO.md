# SsidOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Band** | Pointer to **int32** | SSID band. The lowest bit indicates whether 2.4G is included; the second lowest bit indicates whether 5G is included; the third lowest bit indicates whether 6G is included; 1 means included while 0 means not included. For example, 7(111) means that 2G/5G/6G are enabled; 1(001) means that 2G is enabled. (When 5G is included，it means 5G/5G1/5G2 are enabled.) | [optional] 
**Broadcast** | Pointer to **bool** | SSID broadcast config status. True: enable, false: disable. | [optional] 
**ChooseDevices** | Pointer to **int32** | Choose devices should be a value as follows: 0: Select all devices; 1: Select devices individually. | [optional] 
**DeviceType** | Pointer to **int32** | SSID device type, identify which devices this SSID will take effect; The lowest bit indicates whether [EAP] is included, the second low bit indicates whether [Gateway] is included, 1 means included while 0 means not included; For example, 3(11) means that EAP/Gateway is enabled, 1(01) means that EAP is enabled. | [optional] 
**Enable11r** | Pointer to **bool** | SSID 802.11r config status. true: enabled; false: disabled. | [optional] 
**GuestNetEnable** | Pointer to **bool** | SSID guest network config status. True: enable, false: disable. | [optional] 
**HidePwd** | Pointer to **bool** | SSID password visibility. true: hidden; false: visible. | [optional] 
**Id** | Pointer to **string** | SSID ID | [optional] 
**MloEnable** | Pointer to **bool** | SSID MLO config status. true: enabled; false: disabled. | [optional] 
**Name** | Pointer to **string** | SSID name. It should contain 1 to 32 UTF-8 characters. | [optional] 
**PmfMode** | Pointer to **int32** | SSID PMF mode. It should be a value as follows: 1: Mandatory; 2: Capable; 3: Disable. | [optional] 
**Security** | Pointer to **int32** | SSID security mode; Security should be a value as follows: 0: None; 2: WPA-Enterprise; 3: WPA-Personal; 4: PPSK without RADIUS; 5: PPSK with RADIUS. | [optional] 
**SsidEnable** | Pointer to **bool** | SSID enable status. true: enabled; false: disabled. | [optional] 
**SsidId** | Pointer to **string** | SSID ID, kept for backward compatibility and equivalent to id. This field will be removed in a future release; use id instead. | [optional] 
**VlanEnable** | Pointer to **bool** | SSID VLAN config status. True: enable, false: disable. | [optional] 
**VlanId** | Pointer to **int32** | SSID VLAN ID. This field is required when Parameter [vlanEnable] is true; It should be within the range of 1–4094. | [optional] 
**VlanPoolIds** | Pointer to **string** | SSID VLAN pool IDs. This field is required when Parameter [vlanEnable] is true; The numbers contain in it should be within the range of 1–4094. | [optional] 

## Methods

### NewSsidOpenApiVO

`func NewSsidOpenApiVO() *SsidOpenApiVO`

NewSsidOpenApiVO instantiates a new SsidOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSsidOpenApiVOWithDefaults

`func NewSsidOpenApiVOWithDefaults() *SsidOpenApiVO`

NewSsidOpenApiVOWithDefaults instantiates a new SsidOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBand

`func (o *SsidOpenApiVO) GetBand() int32`

GetBand returns the Band field if non-nil, zero value otherwise.

### GetBandOk

`func (o *SsidOpenApiVO) GetBandOk() (*int32, bool)`

GetBandOk returns a tuple with the Band field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBand

`func (o *SsidOpenApiVO) SetBand(v int32)`

SetBand sets Band field to given value.

### HasBand

`func (o *SsidOpenApiVO) HasBand() bool`

HasBand returns a boolean if a field has been set.

### GetBroadcast

`func (o *SsidOpenApiVO) GetBroadcast() bool`

GetBroadcast returns the Broadcast field if non-nil, zero value otherwise.

### GetBroadcastOk

`func (o *SsidOpenApiVO) GetBroadcastOk() (*bool, bool)`

GetBroadcastOk returns a tuple with the Broadcast field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcast

`func (o *SsidOpenApiVO) SetBroadcast(v bool)`

SetBroadcast sets Broadcast field to given value.

### HasBroadcast

`func (o *SsidOpenApiVO) HasBroadcast() bool`

HasBroadcast returns a boolean if a field has been set.

### GetChooseDevices

`func (o *SsidOpenApiVO) GetChooseDevices() int32`

GetChooseDevices returns the ChooseDevices field if non-nil, zero value otherwise.

### GetChooseDevicesOk

`func (o *SsidOpenApiVO) GetChooseDevicesOk() (*int32, bool)`

GetChooseDevicesOk returns a tuple with the ChooseDevices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChooseDevices

`func (o *SsidOpenApiVO) SetChooseDevices(v int32)`

SetChooseDevices sets ChooseDevices field to given value.

### HasChooseDevices

`func (o *SsidOpenApiVO) HasChooseDevices() bool`

HasChooseDevices returns a boolean if a field has been set.

### GetDeviceType

`func (o *SsidOpenApiVO) GetDeviceType() int32`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *SsidOpenApiVO) GetDeviceTypeOk() (*int32, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *SsidOpenApiVO) SetDeviceType(v int32)`

SetDeviceType sets DeviceType field to given value.

### HasDeviceType

`func (o *SsidOpenApiVO) HasDeviceType() bool`

HasDeviceType returns a boolean if a field has been set.

### GetEnable11r

`func (o *SsidOpenApiVO) GetEnable11r() bool`

GetEnable11r returns the Enable11r field if non-nil, zero value otherwise.

### GetEnable11rOk

`func (o *SsidOpenApiVO) GetEnable11rOk() (*bool, bool)`

GetEnable11rOk returns a tuple with the Enable11r field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable11r

`func (o *SsidOpenApiVO) SetEnable11r(v bool)`

SetEnable11r sets Enable11r field to given value.

### HasEnable11r

`func (o *SsidOpenApiVO) HasEnable11r() bool`

HasEnable11r returns a boolean if a field has been set.

### GetGuestNetEnable

`func (o *SsidOpenApiVO) GetGuestNetEnable() bool`

GetGuestNetEnable returns the GuestNetEnable field if non-nil, zero value otherwise.

### GetGuestNetEnableOk

`func (o *SsidOpenApiVO) GetGuestNetEnableOk() (*bool, bool)`

GetGuestNetEnableOk returns a tuple with the GuestNetEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuestNetEnable

`func (o *SsidOpenApiVO) SetGuestNetEnable(v bool)`

SetGuestNetEnable sets GuestNetEnable field to given value.

### HasGuestNetEnable

`func (o *SsidOpenApiVO) HasGuestNetEnable() bool`

HasGuestNetEnable returns a boolean if a field has been set.

### GetHidePwd

`func (o *SsidOpenApiVO) GetHidePwd() bool`

GetHidePwd returns the HidePwd field if non-nil, zero value otherwise.

### GetHidePwdOk

`func (o *SsidOpenApiVO) GetHidePwdOk() (*bool, bool)`

GetHidePwdOk returns a tuple with the HidePwd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidePwd

`func (o *SsidOpenApiVO) SetHidePwd(v bool)`

SetHidePwd sets HidePwd field to given value.

### HasHidePwd

`func (o *SsidOpenApiVO) HasHidePwd() bool`

HasHidePwd returns a boolean if a field has been set.

### GetId

`func (o *SsidOpenApiVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SsidOpenApiVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SsidOpenApiVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SsidOpenApiVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMloEnable

`func (o *SsidOpenApiVO) GetMloEnable() bool`

GetMloEnable returns the MloEnable field if non-nil, zero value otherwise.

### GetMloEnableOk

`func (o *SsidOpenApiVO) GetMloEnableOk() (*bool, bool)`

GetMloEnableOk returns a tuple with the MloEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMloEnable

`func (o *SsidOpenApiVO) SetMloEnable(v bool)`

SetMloEnable sets MloEnable field to given value.

### HasMloEnable

`func (o *SsidOpenApiVO) HasMloEnable() bool`

HasMloEnable returns a boolean if a field has been set.

### GetName

`func (o *SsidOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SsidOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SsidOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SsidOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPmfMode

`func (o *SsidOpenApiVO) GetPmfMode() int32`

GetPmfMode returns the PmfMode field if non-nil, zero value otherwise.

### GetPmfModeOk

`func (o *SsidOpenApiVO) GetPmfModeOk() (*int32, bool)`

GetPmfModeOk returns a tuple with the PmfMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPmfMode

`func (o *SsidOpenApiVO) SetPmfMode(v int32)`

SetPmfMode sets PmfMode field to given value.

### HasPmfMode

`func (o *SsidOpenApiVO) HasPmfMode() bool`

HasPmfMode returns a boolean if a field has been set.

### GetSecurity

`func (o *SsidOpenApiVO) GetSecurity() int32`

GetSecurity returns the Security field if non-nil, zero value otherwise.

### GetSecurityOk

`func (o *SsidOpenApiVO) GetSecurityOk() (*int32, bool)`

GetSecurityOk returns a tuple with the Security field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurity

`func (o *SsidOpenApiVO) SetSecurity(v int32)`

SetSecurity sets Security field to given value.

### HasSecurity

`func (o *SsidOpenApiVO) HasSecurity() bool`

HasSecurity returns a boolean if a field has been set.

### GetSsidEnable

`func (o *SsidOpenApiVO) GetSsidEnable() bool`

GetSsidEnable returns the SsidEnable field if non-nil, zero value otherwise.

### GetSsidEnableOk

`func (o *SsidOpenApiVO) GetSsidEnableOk() (*bool, bool)`

GetSsidEnableOk returns a tuple with the SsidEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidEnable

`func (o *SsidOpenApiVO) SetSsidEnable(v bool)`

SetSsidEnable sets SsidEnable field to given value.

### HasSsidEnable

`func (o *SsidOpenApiVO) HasSsidEnable() bool`

HasSsidEnable returns a boolean if a field has been set.

### GetSsidId

`func (o *SsidOpenApiVO) GetSsidId() string`

GetSsidId returns the SsidId field if non-nil, zero value otherwise.

### GetSsidIdOk

`func (o *SsidOpenApiVO) GetSsidIdOk() (*string, bool)`

GetSsidIdOk returns a tuple with the SsidId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidId

`func (o *SsidOpenApiVO) SetSsidId(v string)`

SetSsidId sets SsidId field to given value.

### HasSsidId

`func (o *SsidOpenApiVO) HasSsidId() bool`

HasSsidId returns a boolean if a field has been set.

### GetVlanEnable

`func (o *SsidOpenApiVO) GetVlanEnable() bool`

GetVlanEnable returns the VlanEnable field if non-nil, zero value otherwise.

### GetVlanEnableOk

`func (o *SsidOpenApiVO) GetVlanEnableOk() (*bool, bool)`

GetVlanEnableOk returns a tuple with the VlanEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanEnable

`func (o *SsidOpenApiVO) SetVlanEnable(v bool)`

SetVlanEnable sets VlanEnable field to given value.

### HasVlanEnable

`func (o *SsidOpenApiVO) HasVlanEnable() bool`

HasVlanEnable returns a boolean if a field has been set.

### GetVlanId

`func (o *SsidOpenApiVO) GetVlanId() int32`

GetVlanId returns the VlanId field if non-nil, zero value otherwise.

### GetVlanIdOk

`func (o *SsidOpenApiVO) GetVlanIdOk() (*int32, bool)`

GetVlanIdOk returns a tuple with the VlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanId

`func (o *SsidOpenApiVO) SetVlanId(v int32)`

SetVlanId sets VlanId field to given value.

### HasVlanId

`func (o *SsidOpenApiVO) HasVlanId() bool`

HasVlanId returns a boolean if a field has been set.

### GetVlanPoolIds

`func (o *SsidOpenApiVO) GetVlanPoolIds() string`

GetVlanPoolIds returns the VlanPoolIds field if non-nil, zero value otherwise.

### GetVlanPoolIdsOk

`func (o *SsidOpenApiVO) GetVlanPoolIdsOk() (*string, bool)`

GetVlanPoolIdsOk returns a tuple with the VlanPoolIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanPoolIds

`func (o *SsidOpenApiVO) SetVlanPoolIds(v string)`

SetVlanPoolIds sets VlanPoolIds field to given value.

### HasVlanPoolIds

`func (o *SsidOpenApiVO) HasVlanPoolIds() bool`

HasVlanPoolIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



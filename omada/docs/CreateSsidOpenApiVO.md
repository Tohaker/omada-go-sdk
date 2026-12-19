# CreateSsidOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApGroupIds** | Pointer to **[]string** | AP Group ID list that the SSID is associated with. Supports binding to multiple AP groups. At least one of [chooseDevices] and [apGroupIds] must be provided. | [optional] 
**Band** | **int32** | SSID band. The lowest bit indicates whether 2.4G is included; the second lowest bit indicates whether 5G is included; the third lowest bit indicates whether 6G is included; 1 means included while 0 means not included. For example, 7(111) means that 2G/5G/6G are enabled; 1(001) means that 2G is enabled. (When 5G is included，it means 5G/5G1/5G2 are enabled.) Required. | 
**Broadcast** | **bool** | SSID broadcast config status. true: enabled; false: disabled. Required. | 
**ChooseDevices** | Pointer to **int32** | Choose devices should be a value as follows: 0: Select all devices; 1: Select devices individually.At least one of [chooseDevices] and [apGroupIds] must be provided. | [optional] 
**CondBroadcastCtrl** | Pointer to [**CondBroadcastCtrlVO**](CondBroadcastCtrlVO.md) | Condition Broadcast Control config. | [optional] 
**DeviceType** | **int32** | SSID device type, identify which devices this SSID will take effect; The lowest bit indicates whether [EAP] is included, the second low bit indicates whether [Gateway] is included, 1 means included while 0 means not included; For example, 3(11) means that EAP/Gateway is enabled, 1(01) means that EAP is enabled. Required. | 
**Enable11r** | **bool** | SSID 802.11r config status. true: enabled; false: disabled. Required. | 
**EnhancedIotConnectivity** | Pointer to **bool** | SSID Enhanced IoT Connectivity config status. True: enable, false: disable. This configuration can be enabled only when the 5GHz and 6GHz bands are disabled, the parameters [versionEnt] and [versionPsk] are not set to 4, and the following configurations are disabled: [hotspotV2Enable], [bandSteer], [arpCastEnable], [loadBalance], [enable11r], [gikRekeyPskEnable], [pmfMode], [mloEnable]. | [optional] 
**EntSetting** | Pointer to [**SsidEnterpriseSettingOpenApiVO**](SsidEnterpriseSettingOpenApiVO.md) | WPA-Enterprise SSID config. This is necessary when the value of security is 2(WPA-Enterprise). | [optional] 
**GreEnable** | Pointer to **bool** | SSID EoGre Tunnel config status. True: enable, false: disable. This configuration can be enabled only when the [VPN - EoGre Tunnel] global config is enabled; | [optional] 
**GuestNetEnable** | **bool** | SSID guest network config status. true: enabled; false: disabled. Required. | 
**HidePwd** | **bool** | SSID password visibility. true: hidden; false: visible. Required. | 
**MloEnable** | **bool** | SSID MLO config status. true: enabled; false: disabled. Required. | 
**Name** | **string** | SSID name. It should contain 1 to 32 UTF-8 characters. Required. | 
**OweEnable** | Pointer to **bool** | Opportunistic Wireless Encryption, also known as Enhanced Open, is a certification provided by the Wi-Fi Alliance as part of the WPA3 wireless security standard. OWE will enable two wireless VAPs per radio, one for access of OWE-supported stations, and one for access of other stations. An SSID with OWE enabled will be counted as two SSID entries for 2G and 5G. true: enabled; false: disabled. This field can be set to true only when [security] is 0 (None). | [optional] 
**PmfMode** | **int32** | SSID PMF mode. It should be a value as follows: 1: Mandatory; 2: Capable; 3: Disable. Required. | 
**PpskSetting** | Pointer to [**SsidPpskSettingOpenApiVO**](SsidPpskSettingOpenApiVO.md) | PPSK without RADIUS/PPSK without RADIUS SSID config. This is necessary when the value of security is 4(PPSK without RADIUS), 5(PPSK with RADIUS). | [optional] 
**ProhibitWifiShare** | Pointer to **bool** | SSID prohibitWifiShare config status. True: enable, false: disable. | [optional] 
**PskSetting** | Pointer to [**SsidPskSettingOpenApiVO**](SsidPskSettingOpenApiVO.md) | WPA-Personal SSID config. This is necessary when the value of security is 3(WPA-Personal), 4(PPSK without RADIUS), 5(PPSK with RADIUS). | [optional] 
**Security** | **int32** | SSID security mode; Security should be a value as follows: 0: None; 2: WPA-Enterprise; 3: WPA-Personal; 4: PPSK without RADIUS; 5: PPSK with RADIUS. Required. | 
**SsidEnable** | Pointer to **bool** | SSID enable status. true: enabled; false: disabled. | [optional] 
**VlanEnable** | **bool** | SSID VLAN config status. true: enabled; false: disabled. Required. | 
**VlanId** | Pointer to **int32** | SSID VLAN ID. This field is required when Parameter [vlanEnable] is true; It should be within the range of 1–4094. If the field vlanSetting is entered, this field must be null. | [optional] 
**VlanSetting** | Pointer to [**SsidVlanSettingOpenApiVO**](SsidVlanSettingOpenApiVO.md) | This field is required when Parameter [vlanEnable] is true. A newly added field is added to set the SSID VLAN configuration. If the field vlanId is entered, this field must be null. | [optional] 
**WifiCallingEnable** | Pointer to **bool** | SSID Wifi Calling config status. true: enabled; false: disabled. | [optional] 
**WifiCallingId** | Pointer to **string** | The ID of the Wi-Fi calling profile bound to the SSID. When parameter [wifiCallingEnable] is true, it should not be null. | [optional] 

## Methods

### NewCreateSsidOpenApiVO

`func NewCreateSsidOpenApiVO(band int32, broadcast bool, deviceType int32, enable11r bool, guestNetEnable bool, hidePwd bool, mloEnable bool, name string, pmfMode int32, security int32, vlanEnable bool, ) *CreateSsidOpenApiVO`

NewCreateSsidOpenApiVO instantiates a new CreateSsidOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateSsidOpenApiVOWithDefaults

`func NewCreateSsidOpenApiVOWithDefaults() *CreateSsidOpenApiVO`

NewCreateSsidOpenApiVOWithDefaults instantiates a new CreateSsidOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApGroupIds

`func (o *CreateSsidOpenApiVO) GetApGroupIds() []string`

GetApGroupIds returns the ApGroupIds field if non-nil, zero value otherwise.

### GetApGroupIdsOk

`func (o *CreateSsidOpenApiVO) GetApGroupIdsOk() (*[]string, bool)`

GetApGroupIdsOk returns a tuple with the ApGroupIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApGroupIds

`func (o *CreateSsidOpenApiVO) SetApGroupIds(v []string)`

SetApGroupIds sets ApGroupIds field to given value.

### HasApGroupIds

`func (o *CreateSsidOpenApiVO) HasApGroupIds() bool`

HasApGroupIds returns a boolean if a field has been set.

### GetBand

`func (o *CreateSsidOpenApiVO) GetBand() int32`

GetBand returns the Band field if non-nil, zero value otherwise.

### GetBandOk

`func (o *CreateSsidOpenApiVO) GetBandOk() (*int32, bool)`

GetBandOk returns a tuple with the Band field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBand

`func (o *CreateSsidOpenApiVO) SetBand(v int32)`

SetBand sets Band field to given value.


### GetBroadcast

`func (o *CreateSsidOpenApiVO) GetBroadcast() bool`

GetBroadcast returns the Broadcast field if non-nil, zero value otherwise.

### GetBroadcastOk

`func (o *CreateSsidOpenApiVO) GetBroadcastOk() (*bool, bool)`

GetBroadcastOk returns a tuple with the Broadcast field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcast

`func (o *CreateSsidOpenApiVO) SetBroadcast(v bool)`

SetBroadcast sets Broadcast field to given value.


### GetChooseDevices

`func (o *CreateSsidOpenApiVO) GetChooseDevices() int32`

GetChooseDevices returns the ChooseDevices field if non-nil, zero value otherwise.

### GetChooseDevicesOk

`func (o *CreateSsidOpenApiVO) GetChooseDevicesOk() (*int32, bool)`

GetChooseDevicesOk returns a tuple with the ChooseDevices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChooseDevices

`func (o *CreateSsidOpenApiVO) SetChooseDevices(v int32)`

SetChooseDevices sets ChooseDevices field to given value.

### HasChooseDevices

`func (o *CreateSsidOpenApiVO) HasChooseDevices() bool`

HasChooseDevices returns a boolean if a field has been set.

### GetCondBroadcastCtrl

`func (o *CreateSsidOpenApiVO) GetCondBroadcastCtrl() CondBroadcastCtrlVO`

GetCondBroadcastCtrl returns the CondBroadcastCtrl field if non-nil, zero value otherwise.

### GetCondBroadcastCtrlOk

`func (o *CreateSsidOpenApiVO) GetCondBroadcastCtrlOk() (*CondBroadcastCtrlVO, bool)`

GetCondBroadcastCtrlOk returns a tuple with the CondBroadcastCtrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondBroadcastCtrl

`func (o *CreateSsidOpenApiVO) SetCondBroadcastCtrl(v CondBroadcastCtrlVO)`

SetCondBroadcastCtrl sets CondBroadcastCtrl field to given value.

### HasCondBroadcastCtrl

`func (o *CreateSsidOpenApiVO) HasCondBroadcastCtrl() bool`

HasCondBroadcastCtrl returns a boolean if a field has been set.

### GetDeviceType

`func (o *CreateSsidOpenApiVO) GetDeviceType() int32`

GetDeviceType returns the DeviceType field if non-nil, zero value otherwise.

### GetDeviceTypeOk

`func (o *CreateSsidOpenApiVO) GetDeviceTypeOk() (*int32, bool)`

GetDeviceTypeOk returns a tuple with the DeviceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceType

`func (o *CreateSsidOpenApiVO) SetDeviceType(v int32)`

SetDeviceType sets DeviceType field to given value.


### GetEnable11r

`func (o *CreateSsidOpenApiVO) GetEnable11r() bool`

GetEnable11r returns the Enable11r field if non-nil, zero value otherwise.

### GetEnable11rOk

`func (o *CreateSsidOpenApiVO) GetEnable11rOk() (*bool, bool)`

GetEnable11rOk returns a tuple with the Enable11r field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable11r

`func (o *CreateSsidOpenApiVO) SetEnable11r(v bool)`

SetEnable11r sets Enable11r field to given value.


### GetEnhancedIotConnectivity

`func (o *CreateSsidOpenApiVO) GetEnhancedIotConnectivity() bool`

GetEnhancedIotConnectivity returns the EnhancedIotConnectivity field if non-nil, zero value otherwise.

### GetEnhancedIotConnectivityOk

`func (o *CreateSsidOpenApiVO) GetEnhancedIotConnectivityOk() (*bool, bool)`

GetEnhancedIotConnectivityOk returns a tuple with the EnhancedIotConnectivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnhancedIotConnectivity

`func (o *CreateSsidOpenApiVO) SetEnhancedIotConnectivity(v bool)`

SetEnhancedIotConnectivity sets EnhancedIotConnectivity field to given value.

### HasEnhancedIotConnectivity

`func (o *CreateSsidOpenApiVO) HasEnhancedIotConnectivity() bool`

HasEnhancedIotConnectivity returns a boolean if a field has been set.

### GetEntSetting

`func (o *CreateSsidOpenApiVO) GetEntSetting() SsidEnterpriseSettingOpenApiVO`

GetEntSetting returns the EntSetting field if non-nil, zero value otherwise.

### GetEntSettingOk

`func (o *CreateSsidOpenApiVO) GetEntSettingOk() (*SsidEnterpriseSettingOpenApiVO, bool)`

GetEntSettingOk returns a tuple with the EntSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntSetting

`func (o *CreateSsidOpenApiVO) SetEntSetting(v SsidEnterpriseSettingOpenApiVO)`

SetEntSetting sets EntSetting field to given value.

### HasEntSetting

`func (o *CreateSsidOpenApiVO) HasEntSetting() bool`

HasEntSetting returns a boolean if a field has been set.

### GetGreEnable

`func (o *CreateSsidOpenApiVO) GetGreEnable() bool`

GetGreEnable returns the GreEnable field if non-nil, zero value otherwise.

### GetGreEnableOk

`func (o *CreateSsidOpenApiVO) GetGreEnableOk() (*bool, bool)`

GetGreEnableOk returns a tuple with the GreEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGreEnable

`func (o *CreateSsidOpenApiVO) SetGreEnable(v bool)`

SetGreEnable sets GreEnable field to given value.

### HasGreEnable

`func (o *CreateSsidOpenApiVO) HasGreEnable() bool`

HasGreEnable returns a boolean if a field has been set.

### GetGuestNetEnable

`func (o *CreateSsidOpenApiVO) GetGuestNetEnable() bool`

GetGuestNetEnable returns the GuestNetEnable field if non-nil, zero value otherwise.

### GetGuestNetEnableOk

`func (o *CreateSsidOpenApiVO) GetGuestNetEnableOk() (*bool, bool)`

GetGuestNetEnableOk returns a tuple with the GuestNetEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuestNetEnable

`func (o *CreateSsidOpenApiVO) SetGuestNetEnable(v bool)`

SetGuestNetEnable sets GuestNetEnable field to given value.


### GetHidePwd

`func (o *CreateSsidOpenApiVO) GetHidePwd() bool`

GetHidePwd returns the HidePwd field if non-nil, zero value otherwise.

### GetHidePwdOk

`func (o *CreateSsidOpenApiVO) GetHidePwdOk() (*bool, bool)`

GetHidePwdOk returns a tuple with the HidePwd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHidePwd

`func (o *CreateSsidOpenApiVO) SetHidePwd(v bool)`

SetHidePwd sets HidePwd field to given value.


### GetMloEnable

`func (o *CreateSsidOpenApiVO) GetMloEnable() bool`

GetMloEnable returns the MloEnable field if non-nil, zero value otherwise.

### GetMloEnableOk

`func (o *CreateSsidOpenApiVO) GetMloEnableOk() (*bool, bool)`

GetMloEnableOk returns a tuple with the MloEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMloEnable

`func (o *CreateSsidOpenApiVO) SetMloEnable(v bool)`

SetMloEnable sets MloEnable field to given value.


### GetName

`func (o *CreateSsidOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateSsidOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateSsidOpenApiVO) SetName(v string)`

SetName sets Name field to given value.


### GetOweEnable

`func (o *CreateSsidOpenApiVO) GetOweEnable() bool`

GetOweEnable returns the OweEnable field if non-nil, zero value otherwise.

### GetOweEnableOk

`func (o *CreateSsidOpenApiVO) GetOweEnableOk() (*bool, bool)`

GetOweEnableOk returns a tuple with the OweEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOweEnable

`func (o *CreateSsidOpenApiVO) SetOweEnable(v bool)`

SetOweEnable sets OweEnable field to given value.

### HasOweEnable

`func (o *CreateSsidOpenApiVO) HasOweEnable() bool`

HasOweEnable returns a boolean if a field has been set.

### GetPmfMode

`func (o *CreateSsidOpenApiVO) GetPmfMode() int32`

GetPmfMode returns the PmfMode field if non-nil, zero value otherwise.

### GetPmfModeOk

`func (o *CreateSsidOpenApiVO) GetPmfModeOk() (*int32, bool)`

GetPmfModeOk returns a tuple with the PmfMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPmfMode

`func (o *CreateSsidOpenApiVO) SetPmfMode(v int32)`

SetPmfMode sets PmfMode field to given value.


### GetPpskSetting

`func (o *CreateSsidOpenApiVO) GetPpskSetting() SsidPpskSettingOpenApiVO`

GetPpskSetting returns the PpskSetting field if non-nil, zero value otherwise.

### GetPpskSettingOk

`func (o *CreateSsidOpenApiVO) GetPpskSettingOk() (*SsidPpskSettingOpenApiVO, bool)`

GetPpskSettingOk returns a tuple with the PpskSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPpskSetting

`func (o *CreateSsidOpenApiVO) SetPpskSetting(v SsidPpskSettingOpenApiVO)`

SetPpskSetting sets PpskSetting field to given value.

### HasPpskSetting

`func (o *CreateSsidOpenApiVO) HasPpskSetting() bool`

HasPpskSetting returns a boolean if a field has been set.

### GetProhibitWifiShare

`func (o *CreateSsidOpenApiVO) GetProhibitWifiShare() bool`

GetProhibitWifiShare returns the ProhibitWifiShare field if non-nil, zero value otherwise.

### GetProhibitWifiShareOk

`func (o *CreateSsidOpenApiVO) GetProhibitWifiShareOk() (*bool, bool)`

GetProhibitWifiShareOk returns a tuple with the ProhibitWifiShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProhibitWifiShare

`func (o *CreateSsidOpenApiVO) SetProhibitWifiShare(v bool)`

SetProhibitWifiShare sets ProhibitWifiShare field to given value.

### HasProhibitWifiShare

`func (o *CreateSsidOpenApiVO) HasProhibitWifiShare() bool`

HasProhibitWifiShare returns a boolean if a field has been set.

### GetPskSetting

`func (o *CreateSsidOpenApiVO) GetPskSetting() SsidPskSettingOpenApiVO`

GetPskSetting returns the PskSetting field if non-nil, zero value otherwise.

### GetPskSettingOk

`func (o *CreateSsidOpenApiVO) GetPskSettingOk() (*SsidPskSettingOpenApiVO, bool)`

GetPskSettingOk returns a tuple with the PskSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPskSetting

`func (o *CreateSsidOpenApiVO) SetPskSetting(v SsidPskSettingOpenApiVO)`

SetPskSetting sets PskSetting field to given value.

### HasPskSetting

`func (o *CreateSsidOpenApiVO) HasPskSetting() bool`

HasPskSetting returns a boolean if a field has been set.

### GetSecurity

`func (o *CreateSsidOpenApiVO) GetSecurity() int32`

GetSecurity returns the Security field if non-nil, zero value otherwise.

### GetSecurityOk

`func (o *CreateSsidOpenApiVO) GetSecurityOk() (*int32, bool)`

GetSecurityOk returns a tuple with the Security field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurity

`func (o *CreateSsidOpenApiVO) SetSecurity(v int32)`

SetSecurity sets Security field to given value.


### GetSsidEnable

`func (o *CreateSsidOpenApiVO) GetSsidEnable() bool`

GetSsidEnable returns the SsidEnable field if non-nil, zero value otherwise.

### GetSsidEnableOk

`func (o *CreateSsidOpenApiVO) GetSsidEnableOk() (*bool, bool)`

GetSsidEnableOk returns a tuple with the SsidEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidEnable

`func (o *CreateSsidOpenApiVO) SetSsidEnable(v bool)`

SetSsidEnable sets SsidEnable field to given value.

### HasSsidEnable

`func (o *CreateSsidOpenApiVO) HasSsidEnable() bool`

HasSsidEnable returns a boolean if a field has been set.

### GetVlanEnable

`func (o *CreateSsidOpenApiVO) GetVlanEnable() bool`

GetVlanEnable returns the VlanEnable field if non-nil, zero value otherwise.

### GetVlanEnableOk

`func (o *CreateSsidOpenApiVO) GetVlanEnableOk() (*bool, bool)`

GetVlanEnableOk returns a tuple with the VlanEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanEnable

`func (o *CreateSsidOpenApiVO) SetVlanEnable(v bool)`

SetVlanEnable sets VlanEnable field to given value.


### GetVlanId

`func (o *CreateSsidOpenApiVO) GetVlanId() int32`

GetVlanId returns the VlanId field if non-nil, zero value otherwise.

### GetVlanIdOk

`func (o *CreateSsidOpenApiVO) GetVlanIdOk() (*int32, bool)`

GetVlanIdOk returns a tuple with the VlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanId

`func (o *CreateSsidOpenApiVO) SetVlanId(v int32)`

SetVlanId sets VlanId field to given value.

### HasVlanId

`func (o *CreateSsidOpenApiVO) HasVlanId() bool`

HasVlanId returns a boolean if a field has been set.

### GetVlanSetting

`func (o *CreateSsidOpenApiVO) GetVlanSetting() SsidVlanSettingOpenApiVO`

GetVlanSetting returns the VlanSetting field if non-nil, zero value otherwise.

### GetVlanSettingOk

`func (o *CreateSsidOpenApiVO) GetVlanSettingOk() (*SsidVlanSettingOpenApiVO, bool)`

GetVlanSettingOk returns a tuple with the VlanSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVlanSetting

`func (o *CreateSsidOpenApiVO) SetVlanSetting(v SsidVlanSettingOpenApiVO)`

SetVlanSetting sets VlanSetting field to given value.

### HasVlanSetting

`func (o *CreateSsidOpenApiVO) HasVlanSetting() bool`

HasVlanSetting returns a boolean if a field has been set.

### GetWifiCallingEnable

`func (o *CreateSsidOpenApiVO) GetWifiCallingEnable() bool`

GetWifiCallingEnable returns the WifiCallingEnable field if non-nil, zero value otherwise.

### GetWifiCallingEnableOk

`func (o *CreateSsidOpenApiVO) GetWifiCallingEnableOk() (*bool, bool)`

GetWifiCallingEnableOk returns a tuple with the WifiCallingEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWifiCallingEnable

`func (o *CreateSsidOpenApiVO) SetWifiCallingEnable(v bool)`

SetWifiCallingEnable sets WifiCallingEnable field to given value.

### HasWifiCallingEnable

`func (o *CreateSsidOpenApiVO) HasWifiCallingEnable() bool`

HasWifiCallingEnable returns a boolean if a field has been set.

### GetWifiCallingId

`func (o *CreateSsidOpenApiVO) GetWifiCallingId() string`

GetWifiCallingId returns the WifiCallingId field if non-nil, zero value otherwise.

### GetWifiCallingIdOk

`func (o *CreateSsidOpenApiVO) GetWifiCallingIdOk() (*string, bool)`

GetWifiCallingIdOk returns a tuple with the WifiCallingId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWifiCallingId

`func (o *CreateSsidOpenApiVO) SetWifiCallingId(v string)`

SetWifiCallingId sets WifiCallingId field to given value.

### HasWifiCallingId

`func (o *CreateSsidOpenApiVO) HasWifiCallingId() bool`

HasWifiCallingId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



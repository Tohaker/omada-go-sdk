# WirelessRouterWifiInterferenceResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BandWidth** | Pointer to **int32** | Band Width | [optional] 
**Beacon** | Pointer to **int32** | beacon Interval | [optional] 
**Bssid** | Pointer to **string** | bssid | [optional] 
**Channel** | Pointer to **int32** | channel | [optional] 
**Id** | Pointer to **string** | id | [optional] 
**LastSeen** | Pointer to **int64** | Last detect time. | [optional] 
**Mode** | Pointer to **int32** | phyMode | [optional] 
**RadioId** | Pointer to **int32** | radio id | [optional] 
**Security** | Pointer to **int32** | security type. Security should be a value as follows:0: None;1: WEP;2: WPA;3: WPA2;4: WPA/WPA2;5: WPE3-OWE;6: WPA3-EnterPrise;7: WPA2-PSK/WPA3-SAE;8: WPA/WPA2-PSK;9: WPA/WPA2-EnterPrise. | [optional] 
**Signal** | Pointer to **int32** | Signal strength | [optional] 
**Ssid** | Pointer to **string** | ssid | [optional] 

## Methods

### NewWirelessRouterWifiInterferenceResult

`func NewWirelessRouterWifiInterferenceResult() *WirelessRouterWifiInterferenceResult`

NewWirelessRouterWifiInterferenceResult instantiates a new WirelessRouterWifiInterferenceResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWirelessRouterWifiInterferenceResultWithDefaults

`func NewWirelessRouterWifiInterferenceResultWithDefaults() *WirelessRouterWifiInterferenceResult`

NewWirelessRouterWifiInterferenceResultWithDefaults instantiates a new WirelessRouterWifiInterferenceResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandWidth

`func (o *WirelessRouterWifiInterferenceResult) GetBandWidth() int32`

GetBandWidth returns the BandWidth field if non-nil, zero value otherwise.

### GetBandWidthOk

`func (o *WirelessRouterWifiInterferenceResult) GetBandWidthOk() (*int32, bool)`

GetBandWidthOk returns a tuple with the BandWidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandWidth

`func (o *WirelessRouterWifiInterferenceResult) SetBandWidth(v int32)`

SetBandWidth sets BandWidth field to given value.

### HasBandWidth

`func (o *WirelessRouterWifiInterferenceResult) HasBandWidth() bool`

HasBandWidth returns a boolean if a field has been set.

### GetBeacon

`func (o *WirelessRouterWifiInterferenceResult) GetBeacon() int32`

GetBeacon returns the Beacon field if non-nil, zero value otherwise.

### GetBeaconOk

`func (o *WirelessRouterWifiInterferenceResult) GetBeaconOk() (*int32, bool)`

GetBeaconOk returns a tuple with the Beacon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBeacon

`func (o *WirelessRouterWifiInterferenceResult) SetBeacon(v int32)`

SetBeacon sets Beacon field to given value.

### HasBeacon

`func (o *WirelessRouterWifiInterferenceResult) HasBeacon() bool`

HasBeacon returns a boolean if a field has been set.

### GetBssid

`func (o *WirelessRouterWifiInterferenceResult) GetBssid() string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *WirelessRouterWifiInterferenceResult) GetBssidOk() (*string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *WirelessRouterWifiInterferenceResult) SetBssid(v string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *WirelessRouterWifiInterferenceResult) HasBssid() bool`

HasBssid returns a boolean if a field has been set.

### GetChannel

`func (o *WirelessRouterWifiInterferenceResult) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *WirelessRouterWifiInterferenceResult) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *WirelessRouterWifiInterferenceResult) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *WirelessRouterWifiInterferenceResult) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetId

`func (o *WirelessRouterWifiInterferenceResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *WirelessRouterWifiInterferenceResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *WirelessRouterWifiInterferenceResult) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *WirelessRouterWifiInterferenceResult) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLastSeen

`func (o *WirelessRouterWifiInterferenceResult) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *WirelessRouterWifiInterferenceResult) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *WirelessRouterWifiInterferenceResult) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *WirelessRouterWifiInterferenceResult) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetMode

`func (o *WirelessRouterWifiInterferenceResult) GetMode() int32`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *WirelessRouterWifiInterferenceResult) GetModeOk() (*int32, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *WirelessRouterWifiInterferenceResult) SetMode(v int32)`

SetMode sets Mode field to given value.

### HasMode

`func (o *WirelessRouterWifiInterferenceResult) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetRadioId

`func (o *WirelessRouterWifiInterferenceResult) GetRadioId() int32`

GetRadioId returns the RadioId field if non-nil, zero value otherwise.

### GetRadioIdOk

`func (o *WirelessRouterWifiInterferenceResult) GetRadioIdOk() (*int32, bool)`

GetRadioIdOk returns a tuple with the RadioId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadioId

`func (o *WirelessRouterWifiInterferenceResult) SetRadioId(v int32)`

SetRadioId sets RadioId field to given value.

### HasRadioId

`func (o *WirelessRouterWifiInterferenceResult) HasRadioId() bool`

HasRadioId returns a boolean if a field has been set.

### GetSecurity

`func (o *WirelessRouterWifiInterferenceResult) GetSecurity() int32`

GetSecurity returns the Security field if non-nil, zero value otherwise.

### GetSecurityOk

`func (o *WirelessRouterWifiInterferenceResult) GetSecurityOk() (*int32, bool)`

GetSecurityOk returns a tuple with the Security field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurity

`func (o *WirelessRouterWifiInterferenceResult) SetSecurity(v int32)`

SetSecurity sets Security field to given value.

### HasSecurity

`func (o *WirelessRouterWifiInterferenceResult) HasSecurity() bool`

HasSecurity returns a boolean if a field has been set.

### GetSignal

`func (o *WirelessRouterWifiInterferenceResult) GetSignal() int32`

GetSignal returns the Signal field if non-nil, zero value otherwise.

### GetSignalOk

`func (o *WirelessRouterWifiInterferenceResult) GetSignalOk() (*int32, bool)`

GetSignalOk returns a tuple with the Signal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignal

`func (o *WirelessRouterWifiInterferenceResult) SetSignal(v int32)`

SetSignal sets Signal field to given value.

### HasSignal

`func (o *WirelessRouterWifiInterferenceResult) HasSignal() bool`

HasSignal returns a boolean if a field has been set.

### GetSsid

`func (o *WirelessRouterWifiInterferenceResult) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *WirelessRouterWifiInterferenceResult) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *WirelessRouterWifiInterferenceResult) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *WirelessRouterWifiInterferenceResult) HasSsid() bool`

HasSsid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# WirelessRouterFullChannelScanStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FromGlobal** | Pointer to **bool** | If the status from batch full channel detect | [optional] 
**LastSeen** | Pointer to **int64** | The last time full channel detection was triggered. | [optional] 
**Status** | Pointer to **int32** | Full channel detection status of the AP device. Status should be a value as follows: 0: In the unscanned state but the scan result is displayed;1: In the unscanned state, and there is no scan result;3: Scanning. | [optional] 
**WifiInterfStatus** | Pointer to **int32** | Wifi interference detection status of the AP device. Status should be a value as follows: 0: In the unscanned state but the scan result is displayed;1: In the unscanned state, and there is no scan result;3: Scanning. | [optional] 

## Methods

### NewWirelessRouterFullChannelScanStatus

`func NewWirelessRouterFullChannelScanStatus() *WirelessRouterFullChannelScanStatus`

NewWirelessRouterFullChannelScanStatus instantiates a new WirelessRouterFullChannelScanStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWirelessRouterFullChannelScanStatusWithDefaults

`func NewWirelessRouterFullChannelScanStatusWithDefaults() *WirelessRouterFullChannelScanStatus`

NewWirelessRouterFullChannelScanStatusWithDefaults instantiates a new WirelessRouterFullChannelScanStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFromGlobal

`func (o *WirelessRouterFullChannelScanStatus) GetFromGlobal() bool`

GetFromGlobal returns the FromGlobal field if non-nil, zero value otherwise.

### GetFromGlobalOk

`func (o *WirelessRouterFullChannelScanStatus) GetFromGlobalOk() (*bool, bool)`

GetFromGlobalOk returns a tuple with the FromGlobal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromGlobal

`func (o *WirelessRouterFullChannelScanStatus) SetFromGlobal(v bool)`

SetFromGlobal sets FromGlobal field to given value.

### HasFromGlobal

`func (o *WirelessRouterFullChannelScanStatus) HasFromGlobal() bool`

HasFromGlobal returns a boolean if a field has been set.

### GetLastSeen

`func (o *WirelessRouterFullChannelScanStatus) GetLastSeen() int64`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *WirelessRouterFullChannelScanStatus) GetLastSeenOk() (*int64, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *WirelessRouterFullChannelScanStatus) SetLastSeen(v int64)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *WirelessRouterFullChannelScanStatus) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.

### GetStatus

`func (o *WirelessRouterFullChannelScanStatus) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *WirelessRouterFullChannelScanStatus) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *WirelessRouterFullChannelScanStatus) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *WirelessRouterFullChannelScanStatus) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetWifiInterfStatus

`func (o *WirelessRouterFullChannelScanStatus) GetWifiInterfStatus() int32`

GetWifiInterfStatus returns the WifiInterfStatus field if non-nil, zero value otherwise.

### GetWifiInterfStatusOk

`func (o *WirelessRouterFullChannelScanStatus) GetWifiInterfStatusOk() (*int32, bool)`

GetWifiInterfStatusOk returns a tuple with the WifiInterfStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWifiInterfStatus

`func (o *WirelessRouterFullChannelScanStatus) SetWifiInterfStatus(v int32)`

SetWifiInterfStatus sets WifiInterfStatus field to given value.

### HasWifiInterfStatus

`func (o *WirelessRouterFullChannelScanStatus) HasWifiInterfStatus() bool`

HasWifiInterfStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



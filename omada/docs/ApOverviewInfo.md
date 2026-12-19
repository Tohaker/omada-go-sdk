# ApOverviewInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CpuUtil** | Pointer to **int32** | Device cpu util(like 1 means 1% cpu util) | [optional] 
**FirmwareVersion** | Pointer to **string** | Device firmware version | [optional] 
**Ip** | Pointer to **string** | Device IP | [optional] 
**Ipv6List** | Pointer to **[]string** | Device IPv6 | [optional] 
**Mac** | Pointer to **string** | Device MAC, e.g. 00-00-FF-FF-0C-E9 | [optional] 
**MemUtil** | Pointer to **int32** | Device memory util(like 50 means 50% memory util) | [optional] 
**Name** | Pointer to **string** | Device name | [optional] 
**RxRate** | Pointer to **int32** | Device rx rate(unit:bps) | [optional] 
**ShowModel** | Pointer to **string** | Device model | [optional] 
**Status** | Pointer to **int32** | Status of device,status should be a value as follows: 0:Disconnected; 1:Disconnected(Migrating); 10:Provisioning; 11:Configuring; 12:Upgrading; 13:Rebooting; 14:Connected; 15:Connected(Wireless); 16:Connected(Migrating); 17:Connected(Wireless,Migrating); 20:Pending; 21:Pending(Wireless); 22:Adopting; 23:Adopting(Wireless); 24:Adopt Failed; 25:Adopt Failed(Wireless); 26:Managed By Others; 27:Managed By Others(Wireless); 30:Heartbeat Missed; 31:Heartbeat Missed(Wireless); 32:Heartbeat Missed(Migrating); 33:Heartbeat Missed(Wireless,Migrating); 40:Isolated; 41:Isolated(Migrating); 50:Slice Configuring | [optional] 
**StatusCategory** | Pointer to **int32** | Category of device status, statusCategory should be a value as follows: 0:Disconnected; 1:Connected; 2:Pending; 3:Heartbeat Missed; 4:Isolated | [optional] 
**TxRate** | Pointer to **int32** | Device tx rate(unit:bps) | [optional] 
**Type** | Pointer to **string** | Device type | [optional] 
**UptimeLong** | Pointer to **int64** | Device uptime duration, unit: second. | [optional] 
**WirelessLinked** | Pointer to **bool** | Whether AP is wireless linked | [optional] 
**WirelessUplink** | Pointer to [**ApWirelessUplink**](ApWirelessUplink.md) | Wireless uplink info | [optional] 
**WlanId** | Pointer to **string** | WLAN group ID | [optional] 

## Methods

### NewApOverviewInfo

`func NewApOverviewInfo() *ApOverviewInfo`

NewApOverviewInfo instantiates a new ApOverviewInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApOverviewInfoWithDefaults

`func NewApOverviewInfoWithDefaults() *ApOverviewInfo`

NewApOverviewInfoWithDefaults instantiates a new ApOverviewInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCpuUtil

`func (o *ApOverviewInfo) GetCpuUtil() int32`

GetCpuUtil returns the CpuUtil field if non-nil, zero value otherwise.

### GetCpuUtilOk

`func (o *ApOverviewInfo) GetCpuUtilOk() (*int32, bool)`

GetCpuUtilOk returns a tuple with the CpuUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuUtil

`func (o *ApOverviewInfo) SetCpuUtil(v int32)`

SetCpuUtil sets CpuUtil field to given value.

### HasCpuUtil

`func (o *ApOverviewInfo) HasCpuUtil() bool`

HasCpuUtil returns a boolean if a field has been set.

### GetFirmwareVersion

`func (o *ApOverviewInfo) GetFirmwareVersion() string`

GetFirmwareVersion returns the FirmwareVersion field if non-nil, zero value otherwise.

### GetFirmwareVersionOk

`func (o *ApOverviewInfo) GetFirmwareVersionOk() (*string, bool)`

GetFirmwareVersionOk returns a tuple with the FirmwareVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirmwareVersion

`func (o *ApOverviewInfo) SetFirmwareVersion(v string)`

SetFirmwareVersion sets FirmwareVersion field to given value.

### HasFirmwareVersion

`func (o *ApOverviewInfo) HasFirmwareVersion() bool`

HasFirmwareVersion returns a boolean if a field has been set.

### GetIp

`func (o *ApOverviewInfo) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *ApOverviewInfo) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *ApOverviewInfo) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *ApOverviewInfo) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetIpv6List

`func (o *ApOverviewInfo) GetIpv6List() []string`

GetIpv6List returns the Ipv6List field if non-nil, zero value otherwise.

### GetIpv6ListOk

`func (o *ApOverviewInfo) GetIpv6ListOk() (*[]string, bool)`

GetIpv6ListOk returns a tuple with the Ipv6List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6List

`func (o *ApOverviewInfo) SetIpv6List(v []string)`

SetIpv6List sets Ipv6List field to given value.

### HasIpv6List

`func (o *ApOverviewInfo) HasIpv6List() bool`

HasIpv6List returns a boolean if a field has been set.

### GetMac

`func (o *ApOverviewInfo) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ApOverviewInfo) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ApOverviewInfo) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ApOverviewInfo) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMemUtil

`func (o *ApOverviewInfo) GetMemUtil() int32`

GetMemUtil returns the MemUtil field if non-nil, zero value otherwise.

### GetMemUtilOk

`func (o *ApOverviewInfo) GetMemUtilOk() (*int32, bool)`

GetMemUtilOk returns a tuple with the MemUtil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemUtil

`func (o *ApOverviewInfo) SetMemUtil(v int32)`

SetMemUtil sets MemUtil field to given value.

### HasMemUtil

`func (o *ApOverviewInfo) HasMemUtil() bool`

HasMemUtil returns a boolean if a field has been set.

### GetName

`func (o *ApOverviewInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApOverviewInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApOverviewInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApOverviewInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRxRate

`func (o *ApOverviewInfo) GetRxRate() int32`

GetRxRate returns the RxRate field if non-nil, zero value otherwise.

### GetRxRateOk

`func (o *ApOverviewInfo) GetRxRateOk() (*int32, bool)`

GetRxRateOk returns a tuple with the RxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxRate

`func (o *ApOverviewInfo) SetRxRate(v int32)`

SetRxRate sets RxRate field to given value.

### HasRxRate

`func (o *ApOverviewInfo) HasRxRate() bool`

HasRxRate returns a boolean if a field has been set.

### GetShowModel

`func (o *ApOverviewInfo) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *ApOverviewInfo) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *ApOverviewInfo) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *ApOverviewInfo) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStatus

`func (o *ApOverviewInfo) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApOverviewInfo) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApOverviewInfo) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ApOverviewInfo) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetStatusCategory

`func (o *ApOverviewInfo) GetStatusCategory() int32`

GetStatusCategory returns the StatusCategory field if non-nil, zero value otherwise.

### GetStatusCategoryOk

`func (o *ApOverviewInfo) GetStatusCategoryOk() (*int32, bool)`

GetStatusCategoryOk returns a tuple with the StatusCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCategory

`func (o *ApOverviewInfo) SetStatusCategory(v int32)`

SetStatusCategory sets StatusCategory field to given value.

### HasStatusCategory

`func (o *ApOverviewInfo) HasStatusCategory() bool`

HasStatusCategory returns a boolean if a field has been set.

### GetTxRate

`func (o *ApOverviewInfo) GetTxRate() int32`

GetTxRate returns the TxRate field if non-nil, zero value otherwise.

### GetTxRateOk

`func (o *ApOverviewInfo) GetTxRateOk() (*int32, bool)`

GetTxRateOk returns a tuple with the TxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxRate

`func (o *ApOverviewInfo) SetTxRate(v int32)`

SetTxRate sets TxRate field to given value.

### HasTxRate

`func (o *ApOverviewInfo) HasTxRate() bool`

HasTxRate returns a boolean if a field has been set.

### GetType

`func (o *ApOverviewInfo) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApOverviewInfo) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApOverviewInfo) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ApOverviewInfo) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUptimeLong

`func (o *ApOverviewInfo) GetUptimeLong() int64`

GetUptimeLong returns the UptimeLong field if non-nil, zero value otherwise.

### GetUptimeLongOk

`func (o *ApOverviewInfo) GetUptimeLongOk() (*int64, bool)`

GetUptimeLongOk returns a tuple with the UptimeLong field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptimeLong

`func (o *ApOverviewInfo) SetUptimeLong(v int64)`

SetUptimeLong sets UptimeLong field to given value.

### HasUptimeLong

`func (o *ApOverviewInfo) HasUptimeLong() bool`

HasUptimeLong returns a boolean if a field has been set.

### GetWirelessLinked

`func (o *ApOverviewInfo) GetWirelessLinked() bool`

GetWirelessLinked returns the WirelessLinked field if non-nil, zero value otherwise.

### GetWirelessLinkedOk

`func (o *ApOverviewInfo) GetWirelessLinkedOk() (*bool, bool)`

GetWirelessLinkedOk returns a tuple with the WirelessLinked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessLinked

`func (o *ApOverviewInfo) SetWirelessLinked(v bool)`

SetWirelessLinked sets WirelessLinked field to given value.

### HasWirelessLinked

`func (o *ApOverviewInfo) HasWirelessLinked() bool`

HasWirelessLinked returns a boolean if a field has been set.

### GetWirelessUplink

`func (o *ApOverviewInfo) GetWirelessUplink() ApWirelessUplink`

GetWirelessUplink returns the WirelessUplink field if non-nil, zero value otherwise.

### GetWirelessUplinkOk

`func (o *ApOverviewInfo) GetWirelessUplinkOk() (*ApWirelessUplink, bool)`

GetWirelessUplinkOk returns a tuple with the WirelessUplink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessUplink

`func (o *ApOverviewInfo) SetWirelessUplink(v ApWirelessUplink)`

SetWirelessUplink sets WirelessUplink field to given value.

### HasWirelessUplink

`func (o *ApOverviewInfo) HasWirelessUplink() bool`

HasWirelessUplink returns a boolean if a field has been set.

### GetWlanId

`func (o *ApOverviewInfo) GetWlanId() string`

GetWlanId returns the WlanId field if non-nil, zero value otherwise.

### GetWlanIdOk

`func (o *ApOverviewInfo) GetWlanIdOk() (*string, bool)`

GetWlanIdOk returns a tuple with the WlanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWlanId

`func (o *ApOverviewInfo) SetWlanId(v string)`

SetWlanId sets WlanId field to given value.

### HasWlanId

`func (o *ApOverviewInfo) HasWlanId() bool`

HasWlanId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



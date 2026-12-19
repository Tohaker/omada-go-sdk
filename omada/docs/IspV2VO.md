# IspV2VO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadPercent** | Pointer to **float64** | Download utilization. | [optional] 
**DownloadSpeed** | Pointer to **string** | The current download speed. | [optional] 
**DownloadSpeedSet** | Pointer to **int64** | The set download speed. | [optional] 
**InterfaceType** | Pointer to **int32** | Interface type. 0: WAN; 1: Virtual WAN. | [optional] 
**Ip** | Pointer to **string** | Port ip. | [optional] 
**Ipv4Proto** | Pointer to **string** | WAN IPv4 proto. | [optional] 
**Ipv6Addr** | Pointer to **string** | WAN IPv6 address. | [optional] 
**LoadBalance** | Pointer to **string** | Port load balance. | [optional] 
**MaxBandwidth** | Pointer to **int64** | Port max bandwidth. | [optional] 
**Name** | Pointer to **string** | Port name. | [optional] 
**OnLineStatus** | Pointer to **int32** | onLine status, should be a value as follows:1 : online0 : offline | [optional] 
**Port** | Pointer to **int32** | Port id. | [optional] 
**PortUuid** | Pointer to **string** | Port uuid. | [optional] 
**Status** | Pointer to **int32** | Isp status, should be a value as follows:2 : normal ISP1 : primary ISP0 : backup ISP | [optional] 
**Type** | Pointer to **int32** | Port type. 0: WAN. 1: WAN/LAN. 2: LAN. 3: SFP WAN. 4: USB LTE WAN. 5: LTE WAN. 6: DSL WAN | [optional] 
**UploadPercent** | Pointer to **float64** | Upload utilization. | [optional] 
**UploadSpeed** | Pointer to **string** | The current upload speed. | [optional] 
**UploadSpeedSet** | Pointer to **int64** | The set upload speed. | [optional] 
**Uptime** | Pointer to **float64** | Percentage of port uptime over the past 24 hours, with two decimal places. | [optional] 
**VirtualWanEntryId** | Pointer to **int32** | The entry ID of virtual wan. | [optional] 
**VirtualWanId** | Pointer to **string** | Virtual Wan ID. | [optional] 

## Methods

### NewIspV2VO

`func NewIspV2VO() *IspV2VO`

NewIspV2VO instantiates a new IspV2VO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIspV2VOWithDefaults

`func NewIspV2VOWithDefaults() *IspV2VO`

NewIspV2VOWithDefaults instantiates a new IspV2VO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadPercent

`func (o *IspV2VO) GetDownloadPercent() float64`

GetDownloadPercent returns the DownloadPercent field if non-nil, zero value otherwise.

### GetDownloadPercentOk

`func (o *IspV2VO) GetDownloadPercentOk() (*float64, bool)`

GetDownloadPercentOk returns a tuple with the DownloadPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadPercent

`func (o *IspV2VO) SetDownloadPercent(v float64)`

SetDownloadPercent sets DownloadPercent field to given value.

### HasDownloadPercent

`func (o *IspV2VO) HasDownloadPercent() bool`

HasDownloadPercent returns a boolean if a field has been set.

### GetDownloadSpeed

`func (o *IspV2VO) GetDownloadSpeed() string`

GetDownloadSpeed returns the DownloadSpeed field if non-nil, zero value otherwise.

### GetDownloadSpeedOk

`func (o *IspV2VO) GetDownloadSpeedOk() (*string, bool)`

GetDownloadSpeedOk returns a tuple with the DownloadSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadSpeed

`func (o *IspV2VO) SetDownloadSpeed(v string)`

SetDownloadSpeed sets DownloadSpeed field to given value.

### HasDownloadSpeed

`func (o *IspV2VO) HasDownloadSpeed() bool`

HasDownloadSpeed returns a boolean if a field has been set.

### GetDownloadSpeedSet

`func (o *IspV2VO) GetDownloadSpeedSet() int64`

GetDownloadSpeedSet returns the DownloadSpeedSet field if non-nil, zero value otherwise.

### GetDownloadSpeedSetOk

`func (o *IspV2VO) GetDownloadSpeedSetOk() (*int64, bool)`

GetDownloadSpeedSetOk returns a tuple with the DownloadSpeedSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadSpeedSet

`func (o *IspV2VO) SetDownloadSpeedSet(v int64)`

SetDownloadSpeedSet sets DownloadSpeedSet field to given value.

### HasDownloadSpeedSet

`func (o *IspV2VO) HasDownloadSpeedSet() bool`

HasDownloadSpeedSet returns a boolean if a field has been set.

### GetInterfaceType

`func (o *IspV2VO) GetInterfaceType() int32`

GetInterfaceType returns the InterfaceType field if non-nil, zero value otherwise.

### GetInterfaceTypeOk

`func (o *IspV2VO) GetInterfaceTypeOk() (*int32, bool)`

GetInterfaceTypeOk returns a tuple with the InterfaceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceType

`func (o *IspV2VO) SetInterfaceType(v int32)`

SetInterfaceType sets InterfaceType field to given value.

### HasInterfaceType

`func (o *IspV2VO) HasInterfaceType() bool`

HasInterfaceType returns a boolean if a field has been set.

### GetIp

`func (o *IspV2VO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *IspV2VO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *IspV2VO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *IspV2VO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetIpv4Proto

`func (o *IspV2VO) GetIpv4Proto() string`

GetIpv4Proto returns the Ipv4Proto field if non-nil, zero value otherwise.

### GetIpv4ProtoOk

`func (o *IspV2VO) GetIpv4ProtoOk() (*string, bool)`

GetIpv4ProtoOk returns a tuple with the Ipv4Proto field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv4Proto

`func (o *IspV2VO) SetIpv4Proto(v string)`

SetIpv4Proto sets Ipv4Proto field to given value.

### HasIpv4Proto

`func (o *IspV2VO) HasIpv4Proto() bool`

HasIpv4Proto returns a boolean if a field has been set.

### GetIpv6Addr

`func (o *IspV2VO) GetIpv6Addr() string`

GetIpv6Addr returns the Ipv6Addr field if non-nil, zero value otherwise.

### GetIpv6AddrOk

`func (o *IspV2VO) GetIpv6AddrOk() (*string, bool)`

GetIpv6AddrOk returns a tuple with the Ipv6Addr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Addr

`func (o *IspV2VO) SetIpv6Addr(v string)`

SetIpv6Addr sets Ipv6Addr field to given value.

### HasIpv6Addr

`func (o *IspV2VO) HasIpv6Addr() bool`

HasIpv6Addr returns a boolean if a field has been set.

### GetLoadBalance

`func (o *IspV2VO) GetLoadBalance() string`

GetLoadBalance returns the LoadBalance field if non-nil, zero value otherwise.

### GetLoadBalanceOk

`func (o *IspV2VO) GetLoadBalanceOk() (*string, bool)`

GetLoadBalanceOk returns a tuple with the LoadBalance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoadBalance

`func (o *IspV2VO) SetLoadBalance(v string)`

SetLoadBalance sets LoadBalance field to given value.

### HasLoadBalance

`func (o *IspV2VO) HasLoadBalance() bool`

HasLoadBalance returns a boolean if a field has been set.

### GetMaxBandwidth

`func (o *IspV2VO) GetMaxBandwidth() int64`

GetMaxBandwidth returns the MaxBandwidth field if non-nil, zero value otherwise.

### GetMaxBandwidthOk

`func (o *IspV2VO) GetMaxBandwidthOk() (*int64, bool)`

GetMaxBandwidthOk returns a tuple with the MaxBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxBandwidth

`func (o *IspV2VO) SetMaxBandwidth(v int64)`

SetMaxBandwidth sets MaxBandwidth field to given value.

### HasMaxBandwidth

`func (o *IspV2VO) HasMaxBandwidth() bool`

HasMaxBandwidth returns a boolean if a field has been set.

### GetName

`func (o *IspV2VO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IspV2VO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IspV2VO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *IspV2VO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOnLineStatus

`func (o *IspV2VO) GetOnLineStatus() int32`

GetOnLineStatus returns the OnLineStatus field if non-nil, zero value otherwise.

### GetOnLineStatusOk

`func (o *IspV2VO) GetOnLineStatusOk() (*int32, bool)`

GetOnLineStatusOk returns a tuple with the OnLineStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnLineStatus

`func (o *IspV2VO) SetOnLineStatus(v int32)`

SetOnLineStatus sets OnLineStatus field to given value.

### HasOnLineStatus

`func (o *IspV2VO) HasOnLineStatus() bool`

HasOnLineStatus returns a boolean if a field has been set.

### GetPort

`func (o *IspV2VO) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *IspV2VO) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *IspV2VO) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *IspV2VO) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortUuid

`func (o *IspV2VO) GetPortUuid() string`

GetPortUuid returns the PortUuid field if non-nil, zero value otherwise.

### GetPortUuidOk

`func (o *IspV2VO) GetPortUuidOk() (*string, bool)`

GetPortUuidOk returns a tuple with the PortUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortUuid

`func (o *IspV2VO) SetPortUuid(v string)`

SetPortUuid sets PortUuid field to given value.

### HasPortUuid

`func (o *IspV2VO) HasPortUuid() bool`

HasPortUuid returns a boolean if a field has been set.

### GetStatus

`func (o *IspV2VO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *IspV2VO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *IspV2VO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *IspV2VO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetType

`func (o *IspV2VO) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IspV2VO) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IspV2VO) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *IspV2VO) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUploadPercent

`func (o *IspV2VO) GetUploadPercent() float64`

GetUploadPercent returns the UploadPercent field if non-nil, zero value otherwise.

### GetUploadPercentOk

`func (o *IspV2VO) GetUploadPercentOk() (*float64, bool)`

GetUploadPercentOk returns a tuple with the UploadPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadPercent

`func (o *IspV2VO) SetUploadPercent(v float64)`

SetUploadPercent sets UploadPercent field to given value.

### HasUploadPercent

`func (o *IspV2VO) HasUploadPercent() bool`

HasUploadPercent returns a boolean if a field has been set.

### GetUploadSpeed

`func (o *IspV2VO) GetUploadSpeed() string`

GetUploadSpeed returns the UploadSpeed field if non-nil, zero value otherwise.

### GetUploadSpeedOk

`func (o *IspV2VO) GetUploadSpeedOk() (*string, bool)`

GetUploadSpeedOk returns a tuple with the UploadSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadSpeed

`func (o *IspV2VO) SetUploadSpeed(v string)`

SetUploadSpeed sets UploadSpeed field to given value.

### HasUploadSpeed

`func (o *IspV2VO) HasUploadSpeed() bool`

HasUploadSpeed returns a boolean if a field has been set.

### GetUploadSpeedSet

`func (o *IspV2VO) GetUploadSpeedSet() int64`

GetUploadSpeedSet returns the UploadSpeedSet field if non-nil, zero value otherwise.

### GetUploadSpeedSetOk

`func (o *IspV2VO) GetUploadSpeedSetOk() (*int64, bool)`

GetUploadSpeedSetOk returns a tuple with the UploadSpeedSet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUploadSpeedSet

`func (o *IspV2VO) SetUploadSpeedSet(v int64)`

SetUploadSpeedSet sets UploadSpeedSet field to given value.

### HasUploadSpeedSet

`func (o *IspV2VO) HasUploadSpeedSet() bool`

HasUploadSpeedSet returns a boolean if a field has been set.

### GetUptime

`func (o *IspV2VO) GetUptime() float64`

GetUptime returns the Uptime field if non-nil, zero value otherwise.

### GetUptimeOk

`func (o *IspV2VO) GetUptimeOk() (*float64, bool)`

GetUptimeOk returns a tuple with the Uptime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUptime

`func (o *IspV2VO) SetUptime(v float64)`

SetUptime sets Uptime field to given value.

### HasUptime

`func (o *IspV2VO) HasUptime() bool`

HasUptime returns a boolean if a field has been set.

### GetVirtualWanEntryId

`func (o *IspV2VO) GetVirtualWanEntryId() int32`

GetVirtualWanEntryId returns the VirtualWanEntryId field if non-nil, zero value otherwise.

### GetVirtualWanEntryIdOk

`func (o *IspV2VO) GetVirtualWanEntryIdOk() (*int32, bool)`

GetVirtualWanEntryIdOk returns a tuple with the VirtualWanEntryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVirtualWanEntryId

`func (o *IspV2VO) SetVirtualWanEntryId(v int32)`

SetVirtualWanEntryId sets VirtualWanEntryId field to given value.

### HasVirtualWanEntryId

`func (o *IspV2VO) HasVirtualWanEntryId() bool`

HasVirtualWanEntryId returns a boolean if a field has been set.

### GetVirtualWanId

`func (o *IspV2VO) GetVirtualWanId() string`

GetVirtualWanId returns the VirtualWanId field if non-nil, zero value otherwise.

### GetVirtualWanIdOk

`func (o *IspV2VO) GetVirtualWanIdOk() (*string, bool)`

GetVirtualWanIdOk returns a tuple with the VirtualWanId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVirtualWanId

`func (o *IspV2VO) SetVirtualWanId(v string)`

SetVirtualWanId sets VirtualWanId field to given value.

### HasVirtualWanId

`func (o *IspV2VO) HasVirtualWanId() bool`

HasVirtualWanId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# OsgCapVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CableTestSupport** | Pointer to **bool** | Whether cable test is supported | [optional] 
**NeedFullSync** | Pointer to **bool** | Whether full sync button is clickable | [optional] 
**StormRateModeSupport** | Pointer to **bool** | Whether storm rate mode is supported | [optional] 
**SupportArpTable** | Pointer to **bool** | Whether ARP table can be obtained from Gateway | [optional] 
**SupportArpTableGet** | Pointer to **bool** | Whether ARP table can be obtained from Gateway via GET | [optional] 
**SupportClientPortInfo** | Pointer to **bool** | Whether client port information is displayed in detail page | [optional] 
**SupportConfigSync** | Pointer to **bool** | Whether device supports configuration synchronization | [optional] 
**SupportDhcpClient** | Pointer to **bool** | Whether DHCP client can be obtained from Gateway | [optional] 
**SupportHwOffloadWithDpiEnable** | Pointer to **bool** | Whether hardware offload can be enabled with DPI | [optional] 
**SupportHwOffloadWithIpsEnable** | Pointer to **bool** | Whether hardware offload can be enabled with IPS | [optional] 
**SupportRunningConfig** | Pointer to **bool** | Whether device supports show running config | [optional] 
**SupportTagNetwork** | Pointer to **bool** | Whether tagged network is supported | [optional] 

## Methods

### NewOsgCapVO

`func NewOsgCapVO() *OsgCapVO`

NewOsgCapVO instantiates a new OsgCapVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgCapVOWithDefaults

`func NewOsgCapVOWithDefaults() *OsgCapVO`

NewOsgCapVOWithDefaults instantiates a new OsgCapVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCableTestSupport

`func (o *OsgCapVO) GetCableTestSupport() bool`

GetCableTestSupport returns the CableTestSupport field if non-nil, zero value otherwise.

### GetCableTestSupportOk

`func (o *OsgCapVO) GetCableTestSupportOk() (*bool, bool)`

GetCableTestSupportOk returns a tuple with the CableTestSupport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCableTestSupport

`func (o *OsgCapVO) SetCableTestSupport(v bool)`

SetCableTestSupport sets CableTestSupport field to given value.

### HasCableTestSupport

`func (o *OsgCapVO) HasCableTestSupport() bool`

HasCableTestSupport returns a boolean if a field has been set.

### GetNeedFullSync

`func (o *OsgCapVO) GetNeedFullSync() bool`

GetNeedFullSync returns the NeedFullSync field if non-nil, zero value otherwise.

### GetNeedFullSyncOk

`func (o *OsgCapVO) GetNeedFullSyncOk() (*bool, bool)`

GetNeedFullSyncOk returns a tuple with the NeedFullSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNeedFullSync

`func (o *OsgCapVO) SetNeedFullSync(v bool)`

SetNeedFullSync sets NeedFullSync field to given value.

### HasNeedFullSync

`func (o *OsgCapVO) HasNeedFullSync() bool`

HasNeedFullSync returns a boolean if a field has been set.

### GetStormRateModeSupport

`func (o *OsgCapVO) GetStormRateModeSupport() bool`

GetStormRateModeSupport returns the StormRateModeSupport field if non-nil, zero value otherwise.

### GetStormRateModeSupportOk

`func (o *OsgCapVO) GetStormRateModeSupportOk() (*bool, bool)`

GetStormRateModeSupportOk returns a tuple with the StormRateModeSupport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStormRateModeSupport

`func (o *OsgCapVO) SetStormRateModeSupport(v bool)`

SetStormRateModeSupport sets StormRateModeSupport field to given value.

### HasStormRateModeSupport

`func (o *OsgCapVO) HasStormRateModeSupport() bool`

HasStormRateModeSupport returns a boolean if a field has been set.

### GetSupportArpTable

`func (o *OsgCapVO) GetSupportArpTable() bool`

GetSupportArpTable returns the SupportArpTable field if non-nil, zero value otherwise.

### GetSupportArpTableOk

`func (o *OsgCapVO) GetSupportArpTableOk() (*bool, bool)`

GetSupportArpTableOk returns a tuple with the SupportArpTable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportArpTable

`func (o *OsgCapVO) SetSupportArpTable(v bool)`

SetSupportArpTable sets SupportArpTable field to given value.

### HasSupportArpTable

`func (o *OsgCapVO) HasSupportArpTable() bool`

HasSupportArpTable returns a boolean if a field has been set.

### GetSupportArpTableGet

`func (o *OsgCapVO) GetSupportArpTableGet() bool`

GetSupportArpTableGet returns the SupportArpTableGet field if non-nil, zero value otherwise.

### GetSupportArpTableGetOk

`func (o *OsgCapVO) GetSupportArpTableGetOk() (*bool, bool)`

GetSupportArpTableGetOk returns a tuple with the SupportArpTableGet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportArpTableGet

`func (o *OsgCapVO) SetSupportArpTableGet(v bool)`

SetSupportArpTableGet sets SupportArpTableGet field to given value.

### HasSupportArpTableGet

`func (o *OsgCapVO) HasSupportArpTableGet() bool`

HasSupportArpTableGet returns a boolean if a field has been set.

### GetSupportClientPortInfo

`func (o *OsgCapVO) GetSupportClientPortInfo() bool`

GetSupportClientPortInfo returns the SupportClientPortInfo field if non-nil, zero value otherwise.

### GetSupportClientPortInfoOk

`func (o *OsgCapVO) GetSupportClientPortInfoOk() (*bool, bool)`

GetSupportClientPortInfoOk returns a tuple with the SupportClientPortInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportClientPortInfo

`func (o *OsgCapVO) SetSupportClientPortInfo(v bool)`

SetSupportClientPortInfo sets SupportClientPortInfo field to given value.

### HasSupportClientPortInfo

`func (o *OsgCapVO) HasSupportClientPortInfo() bool`

HasSupportClientPortInfo returns a boolean if a field has been set.

### GetSupportConfigSync

`func (o *OsgCapVO) GetSupportConfigSync() bool`

GetSupportConfigSync returns the SupportConfigSync field if non-nil, zero value otherwise.

### GetSupportConfigSyncOk

`func (o *OsgCapVO) GetSupportConfigSyncOk() (*bool, bool)`

GetSupportConfigSyncOk returns a tuple with the SupportConfigSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportConfigSync

`func (o *OsgCapVO) SetSupportConfigSync(v bool)`

SetSupportConfigSync sets SupportConfigSync field to given value.

### HasSupportConfigSync

`func (o *OsgCapVO) HasSupportConfigSync() bool`

HasSupportConfigSync returns a boolean if a field has been set.

### GetSupportDhcpClient

`func (o *OsgCapVO) GetSupportDhcpClient() bool`

GetSupportDhcpClient returns the SupportDhcpClient field if non-nil, zero value otherwise.

### GetSupportDhcpClientOk

`func (o *OsgCapVO) GetSupportDhcpClientOk() (*bool, bool)`

GetSupportDhcpClientOk returns a tuple with the SupportDhcpClient field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDhcpClient

`func (o *OsgCapVO) SetSupportDhcpClient(v bool)`

SetSupportDhcpClient sets SupportDhcpClient field to given value.

### HasSupportDhcpClient

`func (o *OsgCapVO) HasSupportDhcpClient() bool`

HasSupportDhcpClient returns a boolean if a field has been set.

### GetSupportHwOffloadWithDpiEnable

`func (o *OsgCapVO) GetSupportHwOffloadWithDpiEnable() bool`

GetSupportHwOffloadWithDpiEnable returns the SupportHwOffloadWithDpiEnable field if non-nil, zero value otherwise.

### GetSupportHwOffloadWithDpiEnableOk

`func (o *OsgCapVO) GetSupportHwOffloadWithDpiEnableOk() (*bool, bool)`

GetSupportHwOffloadWithDpiEnableOk returns a tuple with the SupportHwOffloadWithDpiEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportHwOffloadWithDpiEnable

`func (o *OsgCapVO) SetSupportHwOffloadWithDpiEnable(v bool)`

SetSupportHwOffloadWithDpiEnable sets SupportHwOffloadWithDpiEnable field to given value.

### HasSupportHwOffloadWithDpiEnable

`func (o *OsgCapVO) HasSupportHwOffloadWithDpiEnable() bool`

HasSupportHwOffloadWithDpiEnable returns a boolean if a field has been set.

### GetSupportHwOffloadWithIpsEnable

`func (o *OsgCapVO) GetSupportHwOffloadWithIpsEnable() bool`

GetSupportHwOffloadWithIpsEnable returns the SupportHwOffloadWithIpsEnable field if non-nil, zero value otherwise.

### GetSupportHwOffloadWithIpsEnableOk

`func (o *OsgCapVO) GetSupportHwOffloadWithIpsEnableOk() (*bool, bool)`

GetSupportHwOffloadWithIpsEnableOk returns a tuple with the SupportHwOffloadWithIpsEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportHwOffloadWithIpsEnable

`func (o *OsgCapVO) SetSupportHwOffloadWithIpsEnable(v bool)`

SetSupportHwOffloadWithIpsEnable sets SupportHwOffloadWithIpsEnable field to given value.

### HasSupportHwOffloadWithIpsEnable

`func (o *OsgCapVO) HasSupportHwOffloadWithIpsEnable() bool`

HasSupportHwOffloadWithIpsEnable returns a boolean if a field has been set.

### GetSupportRunningConfig

`func (o *OsgCapVO) GetSupportRunningConfig() bool`

GetSupportRunningConfig returns the SupportRunningConfig field if non-nil, zero value otherwise.

### GetSupportRunningConfigOk

`func (o *OsgCapVO) GetSupportRunningConfigOk() (*bool, bool)`

GetSupportRunningConfigOk returns a tuple with the SupportRunningConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRunningConfig

`func (o *OsgCapVO) SetSupportRunningConfig(v bool)`

SetSupportRunningConfig sets SupportRunningConfig field to given value.

### HasSupportRunningConfig

`func (o *OsgCapVO) HasSupportRunningConfig() bool`

HasSupportRunningConfig returns a boolean if a field has been set.

### GetSupportTagNetwork

`func (o *OsgCapVO) GetSupportTagNetwork() bool`

GetSupportTagNetwork returns the SupportTagNetwork field if non-nil, zero value otherwise.

### GetSupportTagNetworkOk

`func (o *OsgCapVO) GetSupportTagNetworkOk() (*bool, bool)`

GetSupportTagNetworkOk returns a tuple with the SupportTagNetwork field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportTagNetwork

`func (o *OsgCapVO) SetSupportTagNetwork(v bool)`

SetSupportTagNetwork sets SupportTagNetwork field to given value.

### HasSupportTagNetwork

`func (o *OsgCapVO) HasSupportTagNetwork() bool`

HasSupportTagNetwork returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



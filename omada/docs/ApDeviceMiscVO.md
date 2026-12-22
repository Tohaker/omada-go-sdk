# ApDeviceMiscVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvailableUplinkPorts** | Pointer to **[]string** |  | [optional] 
**ChannelLimitMode** | Pointer to **int32** |  | [optional] 
**CustomizeRegion** | Pointer to **int32** |  | [optional] 
**LanLagPorts** | Pointer to **[]string** |  | [optional] 
**LanPoePorts** | Pointer to **[]string** |  | [optional] 
**LanPortsNum** | Pointer to **int32** |  | [optional] 
**LanVlanPorts** | Pointer to **[]string** |  | [optional] 
**LimitMaxPower2G** | Pointer to **int32** |  | [optional] 
**LimitMaxPower5G** | Pointer to **int32** |  | [optional] 
**LimitMaxPower5G2** | Pointer to **int32** |  | [optional] 
**LimitMaxPower6G** | Pointer to **int32** |  | [optional] 
**MaxPower2G** | Pointer to **int32** |  | [optional] 
**MaxPower5G** | Pointer to **int32** |  | [optional] 
**MaxPower5G2** | Pointer to **int32** |  | [optional] 
**MaxPower6G** | Pointer to **int32** |  | [optional] 
**MaxPowerOd2G** | Pointer to **int32** |  | [optional] 
**MaxPowerOd5G** | Pointer to **int32** |  | [optional] 
**MaxPowerOd5G2** | Pointer to **int32** |  | [optional] 
**MaxPowerOd6G** | Pointer to **int32** |  | [optional] 
**MinPower2G** | Pointer to **int32** |  | [optional] 
**MinPower5G** | Pointer to **int32** |  | [optional] 
**MinPower5G2** | Pointer to **int32** |  | [optional] 
**MinPower6G** | Pointer to **int32** |  | [optional] 
**Support11ac** | Pointer to **bool** |  | [optional] 
**Support2g** | Pointer to **bool** |  | [optional] 
**Support5g** | Pointer to **bool** |  | [optional] 
**Support5g2** | Pointer to **bool** |  | [optional] 
**Support6g** | Pointer to **bool** |  | [optional] 
**SupportArpTable** | Pointer to **bool** |  | [optional] 
**SupportBridge** | Pointer to **int32** |  | [optional] 
**SupportCapture** | Pointer to **bool** |  | [optional] 
**SupportChannelLimit** | Pointer to **bool** |  | [optional] 
**SupportChannelRange** | Pointer to **bool** |  | [optional] 
**SupportDfs** | Pointer to **int32** |  | [optional] 
**SupportDnsLoopUp** | Pointer to **bool** |  | [optional] 
**SupportLag** | Pointer to **bool** |  | [optional] 
**SupportLldp** | Pointer to **int32** |  | [optional] 
**SupportMesh** | Pointer to **int32** |  | [optional] 
**SupportNetworkCheck** | Pointer to **bool** |  | [optional] 
**SupportOuiMacFilter** | Pointer to **bool** |  | [optional] 
**SupportP2P** | Pointer to **bool** |  | [optional] 
**SupportPing** | Pointer to **bool** |  | [optional] 
**SupportRoaming** | Pointer to **int32** |  | [optional] 
**SupportTerminal** | Pointer to **bool** |  | [optional] 
**SupportTraceroute** | Pointer to **bool** |  | [optional] 
**SupportUplinkPortConfig** | Pointer to **bool** |  | [optional] 

## Methods

### NewApDeviceMiscVO

`func NewApDeviceMiscVO() *ApDeviceMiscVO`

NewApDeviceMiscVO instantiates a new ApDeviceMiscVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApDeviceMiscVOWithDefaults

`func NewApDeviceMiscVOWithDefaults() *ApDeviceMiscVO`

NewApDeviceMiscVOWithDefaults instantiates a new ApDeviceMiscVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailableUplinkPorts

`func (o *ApDeviceMiscVO) GetAvailableUplinkPorts() []string`

GetAvailableUplinkPorts returns the AvailableUplinkPorts field if non-nil, zero value otherwise.

### GetAvailableUplinkPortsOk

`func (o *ApDeviceMiscVO) GetAvailableUplinkPortsOk() (*[]string, bool)`

GetAvailableUplinkPortsOk returns a tuple with the AvailableUplinkPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableUplinkPorts

`func (o *ApDeviceMiscVO) SetAvailableUplinkPorts(v []string)`

SetAvailableUplinkPorts sets AvailableUplinkPorts field to given value.

### HasAvailableUplinkPorts

`func (o *ApDeviceMiscVO) HasAvailableUplinkPorts() bool`

HasAvailableUplinkPorts returns a boolean if a field has been set.

### GetChannelLimitMode

`func (o *ApDeviceMiscVO) GetChannelLimitMode() int32`

GetChannelLimitMode returns the ChannelLimitMode field if non-nil, zero value otherwise.

### GetChannelLimitModeOk

`func (o *ApDeviceMiscVO) GetChannelLimitModeOk() (*int32, bool)`

GetChannelLimitModeOk returns a tuple with the ChannelLimitMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelLimitMode

`func (o *ApDeviceMiscVO) SetChannelLimitMode(v int32)`

SetChannelLimitMode sets ChannelLimitMode field to given value.

### HasChannelLimitMode

`func (o *ApDeviceMiscVO) HasChannelLimitMode() bool`

HasChannelLimitMode returns a boolean if a field has been set.

### GetCustomizeRegion

`func (o *ApDeviceMiscVO) GetCustomizeRegion() int32`

GetCustomizeRegion returns the CustomizeRegion field if non-nil, zero value otherwise.

### GetCustomizeRegionOk

`func (o *ApDeviceMiscVO) GetCustomizeRegionOk() (*int32, bool)`

GetCustomizeRegionOk returns a tuple with the CustomizeRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomizeRegion

`func (o *ApDeviceMiscVO) SetCustomizeRegion(v int32)`

SetCustomizeRegion sets CustomizeRegion field to given value.

### HasCustomizeRegion

`func (o *ApDeviceMiscVO) HasCustomizeRegion() bool`

HasCustomizeRegion returns a boolean if a field has been set.

### GetLanLagPorts

`func (o *ApDeviceMiscVO) GetLanLagPorts() []string`

GetLanLagPorts returns the LanLagPorts field if non-nil, zero value otherwise.

### GetLanLagPortsOk

`func (o *ApDeviceMiscVO) GetLanLagPortsOk() (*[]string, bool)`

GetLanLagPortsOk returns a tuple with the LanLagPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanLagPorts

`func (o *ApDeviceMiscVO) SetLanLagPorts(v []string)`

SetLanLagPorts sets LanLagPorts field to given value.

### HasLanLagPorts

`func (o *ApDeviceMiscVO) HasLanLagPorts() bool`

HasLanLagPorts returns a boolean if a field has been set.

### GetLanPoePorts

`func (o *ApDeviceMiscVO) GetLanPoePorts() []string`

GetLanPoePorts returns the LanPoePorts field if non-nil, zero value otherwise.

### GetLanPoePortsOk

`func (o *ApDeviceMiscVO) GetLanPoePortsOk() (*[]string, bool)`

GetLanPoePortsOk returns a tuple with the LanPoePorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanPoePorts

`func (o *ApDeviceMiscVO) SetLanPoePorts(v []string)`

SetLanPoePorts sets LanPoePorts field to given value.

### HasLanPoePorts

`func (o *ApDeviceMiscVO) HasLanPoePorts() bool`

HasLanPoePorts returns a boolean if a field has been set.

### GetLanPortsNum

`func (o *ApDeviceMiscVO) GetLanPortsNum() int32`

GetLanPortsNum returns the LanPortsNum field if non-nil, zero value otherwise.

### GetLanPortsNumOk

`func (o *ApDeviceMiscVO) GetLanPortsNumOk() (*int32, bool)`

GetLanPortsNumOk returns a tuple with the LanPortsNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanPortsNum

`func (o *ApDeviceMiscVO) SetLanPortsNum(v int32)`

SetLanPortsNum sets LanPortsNum field to given value.

### HasLanPortsNum

`func (o *ApDeviceMiscVO) HasLanPortsNum() bool`

HasLanPortsNum returns a boolean if a field has been set.

### GetLanVlanPorts

`func (o *ApDeviceMiscVO) GetLanVlanPorts() []string`

GetLanVlanPorts returns the LanVlanPorts field if non-nil, zero value otherwise.

### GetLanVlanPortsOk

`func (o *ApDeviceMiscVO) GetLanVlanPortsOk() (*[]string, bool)`

GetLanVlanPortsOk returns a tuple with the LanVlanPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanVlanPorts

`func (o *ApDeviceMiscVO) SetLanVlanPorts(v []string)`

SetLanVlanPorts sets LanVlanPorts field to given value.

### HasLanVlanPorts

`func (o *ApDeviceMiscVO) HasLanVlanPorts() bool`

HasLanVlanPorts returns a boolean if a field has been set.

### GetLimitMaxPower2G

`func (o *ApDeviceMiscVO) GetLimitMaxPower2G() int32`

GetLimitMaxPower2G returns the LimitMaxPower2G field if non-nil, zero value otherwise.

### GetLimitMaxPower2GOk

`func (o *ApDeviceMiscVO) GetLimitMaxPower2GOk() (*int32, bool)`

GetLimitMaxPower2GOk returns a tuple with the LimitMaxPower2G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitMaxPower2G

`func (o *ApDeviceMiscVO) SetLimitMaxPower2G(v int32)`

SetLimitMaxPower2G sets LimitMaxPower2G field to given value.

### HasLimitMaxPower2G

`func (o *ApDeviceMiscVO) HasLimitMaxPower2G() bool`

HasLimitMaxPower2G returns a boolean if a field has been set.

### GetLimitMaxPower5G

`func (o *ApDeviceMiscVO) GetLimitMaxPower5G() int32`

GetLimitMaxPower5G returns the LimitMaxPower5G field if non-nil, zero value otherwise.

### GetLimitMaxPower5GOk

`func (o *ApDeviceMiscVO) GetLimitMaxPower5GOk() (*int32, bool)`

GetLimitMaxPower5GOk returns a tuple with the LimitMaxPower5G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitMaxPower5G

`func (o *ApDeviceMiscVO) SetLimitMaxPower5G(v int32)`

SetLimitMaxPower5G sets LimitMaxPower5G field to given value.

### HasLimitMaxPower5G

`func (o *ApDeviceMiscVO) HasLimitMaxPower5G() bool`

HasLimitMaxPower5G returns a boolean if a field has been set.

### GetLimitMaxPower5G2

`func (o *ApDeviceMiscVO) GetLimitMaxPower5G2() int32`

GetLimitMaxPower5G2 returns the LimitMaxPower5G2 field if non-nil, zero value otherwise.

### GetLimitMaxPower5G2Ok

`func (o *ApDeviceMiscVO) GetLimitMaxPower5G2Ok() (*int32, bool)`

GetLimitMaxPower5G2Ok returns a tuple with the LimitMaxPower5G2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitMaxPower5G2

`func (o *ApDeviceMiscVO) SetLimitMaxPower5G2(v int32)`

SetLimitMaxPower5G2 sets LimitMaxPower5G2 field to given value.

### HasLimitMaxPower5G2

`func (o *ApDeviceMiscVO) HasLimitMaxPower5G2() bool`

HasLimitMaxPower5G2 returns a boolean if a field has been set.

### GetLimitMaxPower6G

`func (o *ApDeviceMiscVO) GetLimitMaxPower6G() int32`

GetLimitMaxPower6G returns the LimitMaxPower6G field if non-nil, zero value otherwise.

### GetLimitMaxPower6GOk

`func (o *ApDeviceMiscVO) GetLimitMaxPower6GOk() (*int32, bool)`

GetLimitMaxPower6GOk returns a tuple with the LimitMaxPower6G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitMaxPower6G

`func (o *ApDeviceMiscVO) SetLimitMaxPower6G(v int32)`

SetLimitMaxPower6G sets LimitMaxPower6G field to given value.

### HasLimitMaxPower6G

`func (o *ApDeviceMiscVO) HasLimitMaxPower6G() bool`

HasLimitMaxPower6G returns a boolean if a field has been set.

### GetMaxPower2G

`func (o *ApDeviceMiscVO) GetMaxPower2G() int32`

GetMaxPower2G returns the MaxPower2G field if non-nil, zero value otherwise.

### GetMaxPower2GOk

`func (o *ApDeviceMiscVO) GetMaxPower2GOk() (*int32, bool)`

GetMaxPower2GOk returns a tuple with the MaxPower2G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPower2G

`func (o *ApDeviceMiscVO) SetMaxPower2G(v int32)`

SetMaxPower2G sets MaxPower2G field to given value.

### HasMaxPower2G

`func (o *ApDeviceMiscVO) HasMaxPower2G() bool`

HasMaxPower2G returns a boolean if a field has been set.

### GetMaxPower5G

`func (o *ApDeviceMiscVO) GetMaxPower5G() int32`

GetMaxPower5G returns the MaxPower5G field if non-nil, zero value otherwise.

### GetMaxPower5GOk

`func (o *ApDeviceMiscVO) GetMaxPower5GOk() (*int32, bool)`

GetMaxPower5GOk returns a tuple with the MaxPower5G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPower5G

`func (o *ApDeviceMiscVO) SetMaxPower5G(v int32)`

SetMaxPower5G sets MaxPower5G field to given value.

### HasMaxPower5G

`func (o *ApDeviceMiscVO) HasMaxPower5G() bool`

HasMaxPower5G returns a boolean if a field has been set.

### GetMaxPower5G2

`func (o *ApDeviceMiscVO) GetMaxPower5G2() int32`

GetMaxPower5G2 returns the MaxPower5G2 field if non-nil, zero value otherwise.

### GetMaxPower5G2Ok

`func (o *ApDeviceMiscVO) GetMaxPower5G2Ok() (*int32, bool)`

GetMaxPower5G2Ok returns a tuple with the MaxPower5G2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPower5G2

`func (o *ApDeviceMiscVO) SetMaxPower5G2(v int32)`

SetMaxPower5G2 sets MaxPower5G2 field to given value.

### HasMaxPower5G2

`func (o *ApDeviceMiscVO) HasMaxPower5G2() bool`

HasMaxPower5G2 returns a boolean if a field has been set.

### GetMaxPower6G

`func (o *ApDeviceMiscVO) GetMaxPower6G() int32`

GetMaxPower6G returns the MaxPower6G field if non-nil, zero value otherwise.

### GetMaxPower6GOk

`func (o *ApDeviceMiscVO) GetMaxPower6GOk() (*int32, bool)`

GetMaxPower6GOk returns a tuple with the MaxPower6G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPower6G

`func (o *ApDeviceMiscVO) SetMaxPower6G(v int32)`

SetMaxPower6G sets MaxPower6G field to given value.

### HasMaxPower6G

`func (o *ApDeviceMiscVO) HasMaxPower6G() bool`

HasMaxPower6G returns a boolean if a field has been set.

### GetMaxPowerOd2G

`func (o *ApDeviceMiscVO) GetMaxPowerOd2G() int32`

GetMaxPowerOd2G returns the MaxPowerOd2G field if non-nil, zero value otherwise.

### GetMaxPowerOd2GOk

`func (o *ApDeviceMiscVO) GetMaxPowerOd2GOk() (*int32, bool)`

GetMaxPowerOd2GOk returns a tuple with the MaxPowerOd2G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPowerOd2G

`func (o *ApDeviceMiscVO) SetMaxPowerOd2G(v int32)`

SetMaxPowerOd2G sets MaxPowerOd2G field to given value.

### HasMaxPowerOd2G

`func (o *ApDeviceMiscVO) HasMaxPowerOd2G() bool`

HasMaxPowerOd2G returns a boolean if a field has been set.

### GetMaxPowerOd5G

`func (o *ApDeviceMiscVO) GetMaxPowerOd5G() int32`

GetMaxPowerOd5G returns the MaxPowerOd5G field if non-nil, zero value otherwise.

### GetMaxPowerOd5GOk

`func (o *ApDeviceMiscVO) GetMaxPowerOd5GOk() (*int32, bool)`

GetMaxPowerOd5GOk returns a tuple with the MaxPowerOd5G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPowerOd5G

`func (o *ApDeviceMiscVO) SetMaxPowerOd5G(v int32)`

SetMaxPowerOd5G sets MaxPowerOd5G field to given value.

### HasMaxPowerOd5G

`func (o *ApDeviceMiscVO) HasMaxPowerOd5G() bool`

HasMaxPowerOd5G returns a boolean if a field has been set.

### GetMaxPowerOd5G2

`func (o *ApDeviceMiscVO) GetMaxPowerOd5G2() int32`

GetMaxPowerOd5G2 returns the MaxPowerOd5G2 field if non-nil, zero value otherwise.

### GetMaxPowerOd5G2Ok

`func (o *ApDeviceMiscVO) GetMaxPowerOd5G2Ok() (*int32, bool)`

GetMaxPowerOd5G2Ok returns a tuple with the MaxPowerOd5G2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPowerOd5G2

`func (o *ApDeviceMiscVO) SetMaxPowerOd5G2(v int32)`

SetMaxPowerOd5G2 sets MaxPowerOd5G2 field to given value.

### HasMaxPowerOd5G2

`func (o *ApDeviceMiscVO) HasMaxPowerOd5G2() bool`

HasMaxPowerOd5G2 returns a boolean if a field has been set.

### GetMaxPowerOd6G

`func (o *ApDeviceMiscVO) GetMaxPowerOd6G() int32`

GetMaxPowerOd6G returns the MaxPowerOd6G field if non-nil, zero value otherwise.

### GetMaxPowerOd6GOk

`func (o *ApDeviceMiscVO) GetMaxPowerOd6GOk() (*int32, bool)`

GetMaxPowerOd6GOk returns a tuple with the MaxPowerOd6G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxPowerOd6G

`func (o *ApDeviceMiscVO) SetMaxPowerOd6G(v int32)`

SetMaxPowerOd6G sets MaxPowerOd6G field to given value.

### HasMaxPowerOd6G

`func (o *ApDeviceMiscVO) HasMaxPowerOd6G() bool`

HasMaxPowerOd6G returns a boolean if a field has been set.

### GetMinPower2G

`func (o *ApDeviceMiscVO) GetMinPower2G() int32`

GetMinPower2G returns the MinPower2G field if non-nil, zero value otherwise.

### GetMinPower2GOk

`func (o *ApDeviceMiscVO) GetMinPower2GOk() (*int32, bool)`

GetMinPower2GOk returns a tuple with the MinPower2G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinPower2G

`func (o *ApDeviceMiscVO) SetMinPower2G(v int32)`

SetMinPower2G sets MinPower2G field to given value.

### HasMinPower2G

`func (o *ApDeviceMiscVO) HasMinPower2G() bool`

HasMinPower2G returns a boolean if a field has been set.

### GetMinPower5G

`func (o *ApDeviceMiscVO) GetMinPower5G() int32`

GetMinPower5G returns the MinPower5G field if non-nil, zero value otherwise.

### GetMinPower5GOk

`func (o *ApDeviceMiscVO) GetMinPower5GOk() (*int32, bool)`

GetMinPower5GOk returns a tuple with the MinPower5G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinPower5G

`func (o *ApDeviceMiscVO) SetMinPower5G(v int32)`

SetMinPower5G sets MinPower5G field to given value.

### HasMinPower5G

`func (o *ApDeviceMiscVO) HasMinPower5G() bool`

HasMinPower5G returns a boolean if a field has been set.

### GetMinPower5G2

`func (o *ApDeviceMiscVO) GetMinPower5G2() int32`

GetMinPower5G2 returns the MinPower5G2 field if non-nil, zero value otherwise.

### GetMinPower5G2Ok

`func (o *ApDeviceMiscVO) GetMinPower5G2Ok() (*int32, bool)`

GetMinPower5G2Ok returns a tuple with the MinPower5G2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinPower5G2

`func (o *ApDeviceMiscVO) SetMinPower5G2(v int32)`

SetMinPower5G2 sets MinPower5G2 field to given value.

### HasMinPower5G2

`func (o *ApDeviceMiscVO) HasMinPower5G2() bool`

HasMinPower5G2 returns a boolean if a field has been set.

### GetMinPower6G

`func (o *ApDeviceMiscVO) GetMinPower6G() int32`

GetMinPower6G returns the MinPower6G field if non-nil, zero value otherwise.

### GetMinPower6GOk

`func (o *ApDeviceMiscVO) GetMinPower6GOk() (*int32, bool)`

GetMinPower6GOk returns a tuple with the MinPower6G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinPower6G

`func (o *ApDeviceMiscVO) SetMinPower6G(v int32)`

SetMinPower6G sets MinPower6G field to given value.

### HasMinPower6G

`func (o *ApDeviceMiscVO) HasMinPower6G() bool`

HasMinPower6G returns a boolean if a field has been set.

### GetSupport11ac

`func (o *ApDeviceMiscVO) GetSupport11ac() bool`

GetSupport11ac returns the Support11ac field if non-nil, zero value otherwise.

### GetSupport11acOk

`func (o *ApDeviceMiscVO) GetSupport11acOk() (*bool, bool)`

GetSupport11acOk returns a tuple with the Support11ac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport11ac

`func (o *ApDeviceMiscVO) SetSupport11ac(v bool)`

SetSupport11ac sets Support11ac field to given value.

### HasSupport11ac

`func (o *ApDeviceMiscVO) HasSupport11ac() bool`

HasSupport11ac returns a boolean if a field has been set.

### GetSupport2g

`func (o *ApDeviceMiscVO) GetSupport2g() bool`

GetSupport2g returns the Support2g field if non-nil, zero value otherwise.

### GetSupport2gOk

`func (o *ApDeviceMiscVO) GetSupport2gOk() (*bool, bool)`

GetSupport2gOk returns a tuple with the Support2g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport2g

`func (o *ApDeviceMiscVO) SetSupport2g(v bool)`

SetSupport2g sets Support2g field to given value.

### HasSupport2g

`func (o *ApDeviceMiscVO) HasSupport2g() bool`

HasSupport2g returns a boolean if a field has been set.

### GetSupport5g

`func (o *ApDeviceMiscVO) GetSupport5g() bool`

GetSupport5g returns the Support5g field if non-nil, zero value otherwise.

### GetSupport5gOk

`func (o *ApDeviceMiscVO) GetSupport5gOk() (*bool, bool)`

GetSupport5gOk returns a tuple with the Support5g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport5g

`func (o *ApDeviceMiscVO) SetSupport5g(v bool)`

SetSupport5g sets Support5g field to given value.

### HasSupport5g

`func (o *ApDeviceMiscVO) HasSupport5g() bool`

HasSupport5g returns a boolean if a field has been set.

### GetSupport5g2

`func (o *ApDeviceMiscVO) GetSupport5g2() bool`

GetSupport5g2 returns the Support5g2 field if non-nil, zero value otherwise.

### GetSupport5g2Ok

`func (o *ApDeviceMiscVO) GetSupport5g2Ok() (*bool, bool)`

GetSupport5g2Ok returns a tuple with the Support5g2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport5g2

`func (o *ApDeviceMiscVO) SetSupport5g2(v bool)`

SetSupport5g2 sets Support5g2 field to given value.

### HasSupport5g2

`func (o *ApDeviceMiscVO) HasSupport5g2() bool`

HasSupport5g2 returns a boolean if a field has been set.

### GetSupport6g

`func (o *ApDeviceMiscVO) GetSupport6g() bool`

GetSupport6g returns the Support6g field if non-nil, zero value otherwise.

### GetSupport6gOk

`func (o *ApDeviceMiscVO) GetSupport6gOk() (*bool, bool)`

GetSupport6gOk returns a tuple with the Support6g field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupport6g

`func (o *ApDeviceMiscVO) SetSupport6g(v bool)`

SetSupport6g sets Support6g field to given value.

### HasSupport6g

`func (o *ApDeviceMiscVO) HasSupport6g() bool`

HasSupport6g returns a boolean if a field has been set.

### GetSupportArpTable

`func (o *ApDeviceMiscVO) GetSupportArpTable() bool`

GetSupportArpTable returns the SupportArpTable field if non-nil, zero value otherwise.

### GetSupportArpTableOk

`func (o *ApDeviceMiscVO) GetSupportArpTableOk() (*bool, bool)`

GetSupportArpTableOk returns a tuple with the SupportArpTable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportArpTable

`func (o *ApDeviceMiscVO) SetSupportArpTable(v bool)`

SetSupportArpTable sets SupportArpTable field to given value.

### HasSupportArpTable

`func (o *ApDeviceMiscVO) HasSupportArpTable() bool`

HasSupportArpTable returns a boolean if a field has been set.

### GetSupportBridge

`func (o *ApDeviceMiscVO) GetSupportBridge() int32`

GetSupportBridge returns the SupportBridge field if non-nil, zero value otherwise.

### GetSupportBridgeOk

`func (o *ApDeviceMiscVO) GetSupportBridgeOk() (*int32, bool)`

GetSupportBridgeOk returns a tuple with the SupportBridge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportBridge

`func (o *ApDeviceMiscVO) SetSupportBridge(v int32)`

SetSupportBridge sets SupportBridge field to given value.

### HasSupportBridge

`func (o *ApDeviceMiscVO) HasSupportBridge() bool`

HasSupportBridge returns a boolean if a field has been set.

### GetSupportCapture

`func (o *ApDeviceMiscVO) GetSupportCapture() bool`

GetSupportCapture returns the SupportCapture field if non-nil, zero value otherwise.

### GetSupportCaptureOk

`func (o *ApDeviceMiscVO) GetSupportCaptureOk() (*bool, bool)`

GetSupportCaptureOk returns a tuple with the SupportCapture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCapture

`func (o *ApDeviceMiscVO) SetSupportCapture(v bool)`

SetSupportCapture sets SupportCapture field to given value.

### HasSupportCapture

`func (o *ApDeviceMiscVO) HasSupportCapture() bool`

HasSupportCapture returns a boolean if a field has been set.

### GetSupportChannelLimit

`func (o *ApDeviceMiscVO) GetSupportChannelLimit() bool`

GetSupportChannelLimit returns the SupportChannelLimit field if non-nil, zero value otherwise.

### GetSupportChannelLimitOk

`func (o *ApDeviceMiscVO) GetSupportChannelLimitOk() (*bool, bool)`

GetSupportChannelLimitOk returns a tuple with the SupportChannelLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportChannelLimit

`func (o *ApDeviceMiscVO) SetSupportChannelLimit(v bool)`

SetSupportChannelLimit sets SupportChannelLimit field to given value.

### HasSupportChannelLimit

`func (o *ApDeviceMiscVO) HasSupportChannelLimit() bool`

HasSupportChannelLimit returns a boolean if a field has been set.

### GetSupportChannelRange

`func (o *ApDeviceMiscVO) GetSupportChannelRange() bool`

GetSupportChannelRange returns the SupportChannelRange field if non-nil, zero value otherwise.

### GetSupportChannelRangeOk

`func (o *ApDeviceMiscVO) GetSupportChannelRangeOk() (*bool, bool)`

GetSupportChannelRangeOk returns a tuple with the SupportChannelRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportChannelRange

`func (o *ApDeviceMiscVO) SetSupportChannelRange(v bool)`

SetSupportChannelRange sets SupportChannelRange field to given value.

### HasSupportChannelRange

`func (o *ApDeviceMiscVO) HasSupportChannelRange() bool`

HasSupportChannelRange returns a boolean if a field has been set.

### GetSupportDfs

`func (o *ApDeviceMiscVO) GetSupportDfs() int32`

GetSupportDfs returns the SupportDfs field if non-nil, zero value otherwise.

### GetSupportDfsOk

`func (o *ApDeviceMiscVO) GetSupportDfsOk() (*int32, bool)`

GetSupportDfsOk returns a tuple with the SupportDfs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDfs

`func (o *ApDeviceMiscVO) SetSupportDfs(v int32)`

SetSupportDfs sets SupportDfs field to given value.

### HasSupportDfs

`func (o *ApDeviceMiscVO) HasSupportDfs() bool`

HasSupportDfs returns a boolean if a field has been set.

### GetSupportDnsLoopUp

`func (o *ApDeviceMiscVO) GetSupportDnsLoopUp() bool`

GetSupportDnsLoopUp returns the SupportDnsLoopUp field if non-nil, zero value otherwise.

### GetSupportDnsLoopUpOk

`func (o *ApDeviceMiscVO) GetSupportDnsLoopUpOk() (*bool, bool)`

GetSupportDnsLoopUpOk returns a tuple with the SupportDnsLoopUp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportDnsLoopUp

`func (o *ApDeviceMiscVO) SetSupportDnsLoopUp(v bool)`

SetSupportDnsLoopUp sets SupportDnsLoopUp field to given value.

### HasSupportDnsLoopUp

`func (o *ApDeviceMiscVO) HasSupportDnsLoopUp() bool`

HasSupportDnsLoopUp returns a boolean if a field has been set.

### GetSupportLag

`func (o *ApDeviceMiscVO) GetSupportLag() bool`

GetSupportLag returns the SupportLag field if non-nil, zero value otherwise.

### GetSupportLagOk

`func (o *ApDeviceMiscVO) GetSupportLagOk() (*bool, bool)`

GetSupportLagOk returns a tuple with the SupportLag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLag

`func (o *ApDeviceMiscVO) SetSupportLag(v bool)`

SetSupportLag sets SupportLag field to given value.

### HasSupportLag

`func (o *ApDeviceMiscVO) HasSupportLag() bool`

HasSupportLag returns a boolean if a field has been set.

### GetSupportLldp

`func (o *ApDeviceMiscVO) GetSupportLldp() int32`

GetSupportLldp returns the SupportLldp field if non-nil, zero value otherwise.

### GetSupportLldpOk

`func (o *ApDeviceMiscVO) GetSupportLldpOk() (*int32, bool)`

GetSupportLldpOk returns a tuple with the SupportLldp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLldp

`func (o *ApDeviceMiscVO) SetSupportLldp(v int32)`

SetSupportLldp sets SupportLldp field to given value.

### HasSupportLldp

`func (o *ApDeviceMiscVO) HasSupportLldp() bool`

HasSupportLldp returns a boolean if a field has been set.

### GetSupportMesh

`func (o *ApDeviceMiscVO) GetSupportMesh() int32`

GetSupportMesh returns the SupportMesh field if non-nil, zero value otherwise.

### GetSupportMeshOk

`func (o *ApDeviceMiscVO) GetSupportMeshOk() (*int32, bool)`

GetSupportMeshOk returns a tuple with the SupportMesh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMesh

`func (o *ApDeviceMiscVO) SetSupportMesh(v int32)`

SetSupportMesh sets SupportMesh field to given value.

### HasSupportMesh

`func (o *ApDeviceMiscVO) HasSupportMesh() bool`

HasSupportMesh returns a boolean if a field has been set.

### GetSupportNetworkCheck

`func (o *ApDeviceMiscVO) GetSupportNetworkCheck() bool`

GetSupportNetworkCheck returns the SupportNetworkCheck field if non-nil, zero value otherwise.

### GetSupportNetworkCheckOk

`func (o *ApDeviceMiscVO) GetSupportNetworkCheckOk() (*bool, bool)`

GetSupportNetworkCheckOk returns a tuple with the SupportNetworkCheck field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportNetworkCheck

`func (o *ApDeviceMiscVO) SetSupportNetworkCheck(v bool)`

SetSupportNetworkCheck sets SupportNetworkCheck field to given value.

### HasSupportNetworkCheck

`func (o *ApDeviceMiscVO) HasSupportNetworkCheck() bool`

HasSupportNetworkCheck returns a boolean if a field has been set.

### GetSupportOuiMacFilter

`func (o *ApDeviceMiscVO) GetSupportOuiMacFilter() bool`

GetSupportOuiMacFilter returns the SupportOuiMacFilter field if non-nil, zero value otherwise.

### GetSupportOuiMacFilterOk

`func (o *ApDeviceMiscVO) GetSupportOuiMacFilterOk() (*bool, bool)`

GetSupportOuiMacFilterOk returns a tuple with the SupportOuiMacFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOuiMacFilter

`func (o *ApDeviceMiscVO) SetSupportOuiMacFilter(v bool)`

SetSupportOuiMacFilter sets SupportOuiMacFilter field to given value.

### HasSupportOuiMacFilter

`func (o *ApDeviceMiscVO) HasSupportOuiMacFilter() bool`

HasSupportOuiMacFilter returns a boolean if a field has been set.

### GetSupportP2P

`func (o *ApDeviceMiscVO) GetSupportP2P() bool`

GetSupportP2P returns the SupportP2P field if non-nil, zero value otherwise.

### GetSupportP2POk

`func (o *ApDeviceMiscVO) GetSupportP2POk() (*bool, bool)`

GetSupportP2POk returns a tuple with the SupportP2P field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportP2P

`func (o *ApDeviceMiscVO) SetSupportP2P(v bool)`

SetSupportP2P sets SupportP2P field to given value.

### HasSupportP2P

`func (o *ApDeviceMiscVO) HasSupportP2P() bool`

HasSupportP2P returns a boolean if a field has been set.

### GetSupportPing

`func (o *ApDeviceMiscVO) GetSupportPing() bool`

GetSupportPing returns the SupportPing field if non-nil, zero value otherwise.

### GetSupportPingOk

`func (o *ApDeviceMiscVO) GetSupportPingOk() (*bool, bool)`

GetSupportPingOk returns a tuple with the SupportPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPing

`func (o *ApDeviceMiscVO) SetSupportPing(v bool)`

SetSupportPing sets SupportPing field to given value.

### HasSupportPing

`func (o *ApDeviceMiscVO) HasSupportPing() bool`

HasSupportPing returns a boolean if a field has been set.

### GetSupportRoaming

`func (o *ApDeviceMiscVO) GetSupportRoaming() int32`

GetSupportRoaming returns the SupportRoaming field if non-nil, zero value otherwise.

### GetSupportRoamingOk

`func (o *ApDeviceMiscVO) GetSupportRoamingOk() (*int32, bool)`

GetSupportRoamingOk returns a tuple with the SupportRoaming field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportRoaming

`func (o *ApDeviceMiscVO) SetSupportRoaming(v int32)`

SetSupportRoaming sets SupportRoaming field to given value.

### HasSupportRoaming

`func (o *ApDeviceMiscVO) HasSupportRoaming() bool`

HasSupportRoaming returns a boolean if a field has been set.

### GetSupportTerminal

`func (o *ApDeviceMiscVO) GetSupportTerminal() bool`

GetSupportTerminal returns the SupportTerminal field if non-nil, zero value otherwise.

### GetSupportTerminalOk

`func (o *ApDeviceMiscVO) GetSupportTerminalOk() (*bool, bool)`

GetSupportTerminalOk returns a tuple with the SupportTerminal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportTerminal

`func (o *ApDeviceMiscVO) SetSupportTerminal(v bool)`

SetSupportTerminal sets SupportTerminal field to given value.

### HasSupportTerminal

`func (o *ApDeviceMiscVO) HasSupportTerminal() bool`

HasSupportTerminal returns a boolean if a field has been set.

### GetSupportTraceroute

`func (o *ApDeviceMiscVO) GetSupportTraceroute() bool`

GetSupportTraceroute returns the SupportTraceroute field if non-nil, zero value otherwise.

### GetSupportTracerouteOk

`func (o *ApDeviceMiscVO) GetSupportTracerouteOk() (*bool, bool)`

GetSupportTracerouteOk returns a tuple with the SupportTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportTraceroute

`func (o *ApDeviceMiscVO) SetSupportTraceroute(v bool)`

SetSupportTraceroute sets SupportTraceroute field to given value.

### HasSupportTraceroute

`func (o *ApDeviceMiscVO) HasSupportTraceroute() bool`

HasSupportTraceroute returns a boolean if a field has been set.

### GetSupportUplinkPortConfig

`func (o *ApDeviceMiscVO) GetSupportUplinkPortConfig() bool`

GetSupportUplinkPortConfig returns the SupportUplinkPortConfig field if non-nil, zero value otherwise.

### GetSupportUplinkPortConfigOk

`func (o *ApDeviceMiscVO) GetSupportUplinkPortConfigOk() (*bool, bool)`

GetSupportUplinkPortConfigOk returns a tuple with the SupportUplinkPortConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportUplinkPortConfig

`func (o *ApDeviceMiscVO) SetSupportUplinkPortConfig(v bool)`

SetSupportUplinkPortConfig sets SupportUplinkPortConfig field to given value.

### HasSupportUplinkPortConfig

`func (o *ApDeviceMiscVO) HasSupportUplinkPortConfig() bool`

HasSupportUplinkPortConfig returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



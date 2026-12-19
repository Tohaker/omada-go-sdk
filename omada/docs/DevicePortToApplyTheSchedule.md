# DevicePortToApplyTheSchedule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CombinedGateway** | Pointer to **bool** | Indicates whether it is a combined-gateway. | [optional] 
**FirmwareVersion** | Pointer to **string** | Device firmware version. | [optional] 
**HwVersion** | Pointer to **string** | Device hardware version. | [optional] 
**Ip** | Pointer to **string** | Switch IP | [optional] 
**Mac** | Pointer to **string** | Device MAC. | [optional] 
**MlagMsg** | Pointer to [**OswMlagDataVODevicePortToApplyTheSchedule**](OswMlagDataVODevicePortToApplyTheSchedule.md) | MLAG information of the device. Only present when the device is an MLAG member. | [optional] 
**Model** | Pointer to **string** | Device model. | [optional] 
**ModelVersion** | Pointer to **string** | Device model version. | [optional] 
**Name** | Pointer to **string** | Device name. | [optional] 
**PoePort** | Pointer to [**DevicePoePorts**](DevicePoePorts.md) | Device poe ports info. | [optional] 
**Ports** | Pointer to [**DevicePorts**](DevicePorts.md) | Device port status ports info. | [optional] 
**Sn** | Pointer to **string** | Device SN code. | [optional] 
**StackMsg** | Pointer to [**StackMsgVO**](StackMsgVO.md) | Stack information of the device. Only present when the device is a stack member. | [optional] 
**Status** | Pointer to **int32** | Status of device,status should be a value as follows: 0:Disconnected;1:Disconnected(Migrating);10:Provisioning;11:Configuring;12:Upgrading;13:Rebooting;14:Connected;15:Connected(Wireless);16:Connected(Migrating);17:Connected(Wireless,Migrating);20:Pending;21:Pending(Wireless);22:Adopting;23:Adopting(Wireless);24:Adopt Failed;25:Adopt Failed(Wireless);26:Managed By Others;27:Managed By Others(Wireless);30:Heartbeat Missed;31:Heartbeat Missed(Wireless);32:Heartbeat Missed(Migrating);33:Heartbeat Missed(Wireless,Migrating);40:Isolated;41:Isolated(Migrating);50:Slice Configuring | [optional] 
**SupportSchedule** | Pointer to **bool** | Whether the device supports port schedule. true: supported; false: not supported. | [optional] 
**Type** | Pointer to **string** | Device type. \&quot;gateway\&quot;, \&quot;switch\&quot; | [optional] 
**Unit** | Pointer to **int32** | Unit ID of the device in the stack. Only present when the device is a stack member. | [optional] 

## Methods

### NewDevicePortToApplyTheSchedule

`func NewDevicePortToApplyTheSchedule() *DevicePortToApplyTheSchedule`

NewDevicePortToApplyTheSchedule instantiates a new DevicePortToApplyTheSchedule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDevicePortToApplyTheScheduleWithDefaults

`func NewDevicePortToApplyTheScheduleWithDefaults() *DevicePortToApplyTheSchedule`

NewDevicePortToApplyTheScheduleWithDefaults instantiates a new DevicePortToApplyTheSchedule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCombinedGateway

`func (o *DevicePortToApplyTheSchedule) GetCombinedGateway() bool`

GetCombinedGateway returns the CombinedGateway field if non-nil, zero value otherwise.

### GetCombinedGatewayOk

`func (o *DevicePortToApplyTheSchedule) GetCombinedGatewayOk() (*bool, bool)`

GetCombinedGatewayOk returns a tuple with the CombinedGateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCombinedGateway

`func (o *DevicePortToApplyTheSchedule) SetCombinedGateway(v bool)`

SetCombinedGateway sets CombinedGateway field to given value.

### HasCombinedGateway

`func (o *DevicePortToApplyTheSchedule) HasCombinedGateway() bool`

HasCombinedGateway returns a boolean if a field has been set.

### GetFirmwareVersion

`func (o *DevicePortToApplyTheSchedule) GetFirmwareVersion() string`

GetFirmwareVersion returns the FirmwareVersion field if non-nil, zero value otherwise.

### GetFirmwareVersionOk

`func (o *DevicePortToApplyTheSchedule) GetFirmwareVersionOk() (*string, bool)`

GetFirmwareVersionOk returns a tuple with the FirmwareVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirmwareVersion

`func (o *DevicePortToApplyTheSchedule) SetFirmwareVersion(v string)`

SetFirmwareVersion sets FirmwareVersion field to given value.

### HasFirmwareVersion

`func (o *DevicePortToApplyTheSchedule) HasFirmwareVersion() bool`

HasFirmwareVersion returns a boolean if a field has been set.

### GetHwVersion

`func (o *DevicePortToApplyTheSchedule) GetHwVersion() string`

GetHwVersion returns the HwVersion field if non-nil, zero value otherwise.

### GetHwVersionOk

`func (o *DevicePortToApplyTheSchedule) GetHwVersionOk() (*string, bool)`

GetHwVersionOk returns a tuple with the HwVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHwVersion

`func (o *DevicePortToApplyTheSchedule) SetHwVersion(v string)`

SetHwVersion sets HwVersion field to given value.

### HasHwVersion

`func (o *DevicePortToApplyTheSchedule) HasHwVersion() bool`

HasHwVersion returns a boolean if a field has been set.

### GetIp

`func (o *DevicePortToApplyTheSchedule) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *DevicePortToApplyTheSchedule) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *DevicePortToApplyTheSchedule) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *DevicePortToApplyTheSchedule) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetMac

`func (o *DevicePortToApplyTheSchedule) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DevicePortToApplyTheSchedule) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DevicePortToApplyTheSchedule) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DevicePortToApplyTheSchedule) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetMlagMsg

`func (o *DevicePortToApplyTheSchedule) GetMlagMsg() OswMlagDataVODevicePortToApplyTheSchedule`

GetMlagMsg returns the MlagMsg field if non-nil, zero value otherwise.

### GetMlagMsgOk

`func (o *DevicePortToApplyTheSchedule) GetMlagMsgOk() (*OswMlagDataVODevicePortToApplyTheSchedule, bool)`

GetMlagMsgOk returns a tuple with the MlagMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagMsg

`func (o *DevicePortToApplyTheSchedule) SetMlagMsg(v OswMlagDataVODevicePortToApplyTheSchedule)`

SetMlagMsg sets MlagMsg field to given value.

### HasMlagMsg

`func (o *DevicePortToApplyTheSchedule) HasMlagMsg() bool`

HasMlagMsg returns a boolean if a field has been set.

### GetModel

`func (o *DevicePortToApplyTheSchedule) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *DevicePortToApplyTheSchedule) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *DevicePortToApplyTheSchedule) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *DevicePortToApplyTheSchedule) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *DevicePortToApplyTheSchedule) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *DevicePortToApplyTheSchedule) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *DevicePortToApplyTheSchedule) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *DevicePortToApplyTheSchedule) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *DevicePortToApplyTheSchedule) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DevicePortToApplyTheSchedule) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DevicePortToApplyTheSchedule) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DevicePortToApplyTheSchedule) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPoePort

`func (o *DevicePortToApplyTheSchedule) GetPoePort() DevicePoePorts`

GetPoePort returns the PoePort field if non-nil, zero value otherwise.

### GetPoePortOk

`func (o *DevicePortToApplyTheSchedule) GetPoePortOk() (*DevicePoePorts, bool)`

GetPoePortOk returns a tuple with the PoePort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoePort

`func (o *DevicePortToApplyTheSchedule) SetPoePort(v DevicePoePorts)`

SetPoePort sets PoePort field to given value.

### HasPoePort

`func (o *DevicePortToApplyTheSchedule) HasPoePort() bool`

HasPoePort returns a boolean if a field has been set.

### GetPorts

`func (o *DevicePortToApplyTheSchedule) GetPorts() DevicePorts`

GetPorts returns the Ports field if non-nil, zero value otherwise.

### GetPortsOk

`func (o *DevicePortToApplyTheSchedule) GetPortsOk() (*DevicePorts, bool)`

GetPortsOk returns a tuple with the Ports field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPorts

`func (o *DevicePortToApplyTheSchedule) SetPorts(v DevicePorts)`

SetPorts sets Ports field to given value.

### HasPorts

`func (o *DevicePortToApplyTheSchedule) HasPorts() bool`

HasPorts returns a boolean if a field has been set.

### GetSn

`func (o *DevicePortToApplyTheSchedule) GetSn() string`

GetSn returns the Sn field if non-nil, zero value otherwise.

### GetSnOk

`func (o *DevicePortToApplyTheSchedule) GetSnOk() (*string, bool)`

GetSnOk returns a tuple with the Sn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSn

`func (o *DevicePortToApplyTheSchedule) SetSn(v string)`

SetSn sets Sn field to given value.

### HasSn

`func (o *DevicePortToApplyTheSchedule) HasSn() bool`

HasSn returns a boolean if a field has been set.

### GetStackMsg

`func (o *DevicePortToApplyTheSchedule) GetStackMsg() StackMsgVO`

GetStackMsg returns the StackMsg field if non-nil, zero value otherwise.

### GetStackMsgOk

`func (o *DevicePortToApplyTheSchedule) GetStackMsgOk() (*StackMsgVO, bool)`

GetStackMsgOk returns a tuple with the StackMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackMsg

`func (o *DevicePortToApplyTheSchedule) SetStackMsg(v StackMsgVO)`

SetStackMsg sets StackMsg field to given value.

### HasStackMsg

`func (o *DevicePortToApplyTheSchedule) HasStackMsg() bool`

HasStackMsg returns a boolean if a field has been set.

### GetStatus

`func (o *DevicePortToApplyTheSchedule) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *DevicePortToApplyTheSchedule) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *DevicePortToApplyTheSchedule) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *DevicePortToApplyTheSchedule) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetSupportSchedule

`func (o *DevicePortToApplyTheSchedule) GetSupportSchedule() bool`

GetSupportSchedule returns the SupportSchedule field if non-nil, zero value otherwise.

### GetSupportScheduleOk

`func (o *DevicePortToApplyTheSchedule) GetSupportScheduleOk() (*bool, bool)`

GetSupportScheduleOk returns a tuple with the SupportSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSchedule

`func (o *DevicePortToApplyTheSchedule) SetSupportSchedule(v bool)`

SetSupportSchedule sets SupportSchedule field to given value.

### HasSupportSchedule

`func (o *DevicePortToApplyTheSchedule) HasSupportSchedule() bool`

HasSupportSchedule returns a boolean if a field has been set.

### GetType

`func (o *DevicePortToApplyTheSchedule) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DevicePortToApplyTheSchedule) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DevicePortToApplyTheSchedule) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DevicePortToApplyTheSchedule) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUnit

`func (o *DevicePortToApplyTheSchedule) GetUnit() int32`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *DevicePortToApplyTheSchedule) GetUnitOk() (*int32, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *DevicePortToApplyTheSchedule) SetUnit(v int32)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *DevicePortToApplyTheSchedule) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



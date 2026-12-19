# RebootScheduleDeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DetailStatus** | Pointer to **int32** | Status of device,status should be a value as follows: 0:Disconnected;1:Disconnected(Migrating);10:Provisioning;11:Configuring;12:Upgrading;13:Rebooting;14:Connected;15:Connected(Wireless);16:Connected(Migrating);17:Connected(Wireless,Migrating);20:Pending;21:Pending(Wireless);22:Adopting;23:Adopting(Wireless);24:Adopt Failed;25:Adopt Failed(Wireless);26:Managed By Others;27:Managed By Others(Wireless);30:Heartbeat Missed;31:Heartbeat Missed(Wireless);32:Heartbeat Missed(Migrating);33:Heartbeat Missed(Wireless,Migrating);40:Isolated;41:Isolated(Migrating);50:Slice Configuring;100:Repeated;101:Not Initialized;102:Unsupport Firmware | [optional] 
**Mac** | Pointer to **string** | Device MAC | [optional] 
**Model** | Pointer to **string** | Device model name with version | [optional] 
**ModelName** | Pointer to **string** | Device model name | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device,for example:3.0 | [optional] 
**Name** | Pointer to **string** | Device name | [optional] 
**PublicIp** | Pointer to **string** | Device public IP | [optional] 
**Sn** | Pointer to **string** | Device serial number | [optional] 
**Status** | Pointer to **int32** | Category of device status,statusCategory should be a value as follows: 0:Disconnected;1:Connected;2:Pending;3:Heartbeat Missed;4:Isolated | [optional] 
**Type** | Pointer to **string** | Device type:ap、gateway、switch、olt | [optional] 
**Version** | Pointer to **string** | Software version, such as \&quot;2.5.0,\&quot; extracted from DeviceDO.firmwareVersion - \&quot;2.5.0 Build 20190118 Rel. 64821.\&quot; | [optional] 

## Methods

### NewRebootScheduleDeviceInfo

`func NewRebootScheduleDeviceInfo() *RebootScheduleDeviceInfo`

NewRebootScheduleDeviceInfo instantiates a new RebootScheduleDeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRebootScheduleDeviceInfoWithDefaults

`func NewRebootScheduleDeviceInfoWithDefaults() *RebootScheduleDeviceInfo`

NewRebootScheduleDeviceInfoWithDefaults instantiates a new RebootScheduleDeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDetailStatus

`func (o *RebootScheduleDeviceInfo) GetDetailStatus() int32`

GetDetailStatus returns the DetailStatus field if non-nil, zero value otherwise.

### GetDetailStatusOk

`func (o *RebootScheduleDeviceInfo) GetDetailStatusOk() (*int32, bool)`

GetDetailStatusOk returns a tuple with the DetailStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetailStatus

`func (o *RebootScheduleDeviceInfo) SetDetailStatus(v int32)`

SetDetailStatus sets DetailStatus field to given value.

### HasDetailStatus

`func (o *RebootScheduleDeviceInfo) HasDetailStatus() bool`

HasDetailStatus returns a boolean if a field has been set.

### GetMac

`func (o *RebootScheduleDeviceInfo) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *RebootScheduleDeviceInfo) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *RebootScheduleDeviceInfo) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *RebootScheduleDeviceInfo) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *RebootScheduleDeviceInfo) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *RebootScheduleDeviceInfo) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *RebootScheduleDeviceInfo) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *RebootScheduleDeviceInfo) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelName

`func (o *RebootScheduleDeviceInfo) GetModelName() string`

GetModelName returns the ModelName field if non-nil, zero value otherwise.

### GetModelNameOk

`func (o *RebootScheduleDeviceInfo) GetModelNameOk() (*string, bool)`

GetModelNameOk returns a tuple with the ModelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelName

`func (o *RebootScheduleDeviceInfo) SetModelName(v string)`

SetModelName sets ModelName field to given value.

### HasModelName

`func (o *RebootScheduleDeviceInfo) HasModelName() bool`

HasModelName returns a boolean if a field has been set.

### GetModelVersion

`func (o *RebootScheduleDeviceInfo) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *RebootScheduleDeviceInfo) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *RebootScheduleDeviceInfo) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *RebootScheduleDeviceInfo) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *RebootScheduleDeviceInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RebootScheduleDeviceInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RebootScheduleDeviceInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RebootScheduleDeviceInfo) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPublicIp

`func (o *RebootScheduleDeviceInfo) GetPublicIp() string`

GetPublicIp returns the PublicIp field if non-nil, zero value otherwise.

### GetPublicIpOk

`func (o *RebootScheduleDeviceInfo) GetPublicIpOk() (*string, bool)`

GetPublicIpOk returns a tuple with the PublicIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIp

`func (o *RebootScheduleDeviceInfo) SetPublicIp(v string)`

SetPublicIp sets PublicIp field to given value.

### HasPublicIp

`func (o *RebootScheduleDeviceInfo) HasPublicIp() bool`

HasPublicIp returns a boolean if a field has been set.

### GetSn

`func (o *RebootScheduleDeviceInfo) GetSn() string`

GetSn returns the Sn field if non-nil, zero value otherwise.

### GetSnOk

`func (o *RebootScheduleDeviceInfo) GetSnOk() (*string, bool)`

GetSnOk returns a tuple with the Sn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSn

`func (o *RebootScheduleDeviceInfo) SetSn(v string)`

SetSn sets Sn field to given value.

### HasSn

`func (o *RebootScheduleDeviceInfo) HasSn() bool`

HasSn returns a boolean if a field has been set.

### GetStatus

`func (o *RebootScheduleDeviceInfo) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RebootScheduleDeviceInfo) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RebootScheduleDeviceInfo) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RebootScheduleDeviceInfo) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetType

`func (o *RebootScheduleDeviceInfo) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RebootScheduleDeviceInfo) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RebootScheduleDeviceInfo) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *RebootScheduleDeviceInfo) HasType() bool`

HasType returns a boolean if a field has been set.

### GetVersion

`func (o *RebootScheduleDeviceInfo) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *RebootScheduleDeviceInfo) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *RebootScheduleDeviceInfo) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *RebootScheduleDeviceInfo) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



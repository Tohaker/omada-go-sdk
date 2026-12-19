# CableTestDeviceOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceSeriesType** | Pointer to **int32** | Device series type. 0 means basic, 1 means pro. | [optional] 
**FirmwareVersion** | Pointer to **string** | The device firmware version. | [optional] 
**Ip** | Pointer to **string** | Device IP | [optional] 
**Mac** | Pointer to **string** | Device MAC | [optional] 
**Model** | Pointer to **string** | Device model name with version | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device,for example:3.0 | [optional] 
**Name** | Pointer to **string** | Device name | [optional] 
**ShowModel** | Pointer to **string** | The showModel of a SD-WAN candidate device. | [optional] 
**StackId** | Pointer to **string** | Stack ID | [optional] 
**SupportCableTest** | Pointer to **bool** | Whether the device supports cable test. | [optional] 
**Type** | Pointer to **string** | Device type | [optional] 

## Methods

### NewCableTestDeviceOpenApiVO

`func NewCableTestDeviceOpenApiVO() *CableTestDeviceOpenApiVO`

NewCableTestDeviceOpenApiVO instantiates a new CableTestDeviceOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCableTestDeviceOpenApiVOWithDefaults

`func NewCableTestDeviceOpenApiVOWithDefaults() *CableTestDeviceOpenApiVO`

NewCableTestDeviceOpenApiVOWithDefaults instantiates a new CableTestDeviceOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceSeriesType

`func (o *CableTestDeviceOpenApiVO) GetDeviceSeriesType() int32`

GetDeviceSeriesType returns the DeviceSeriesType field if non-nil, zero value otherwise.

### GetDeviceSeriesTypeOk

`func (o *CableTestDeviceOpenApiVO) GetDeviceSeriesTypeOk() (*int32, bool)`

GetDeviceSeriesTypeOk returns a tuple with the DeviceSeriesType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceSeriesType

`func (o *CableTestDeviceOpenApiVO) SetDeviceSeriesType(v int32)`

SetDeviceSeriesType sets DeviceSeriesType field to given value.

### HasDeviceSeriesType

`func (o *CableTestDeviceOpenApiVO) HasDeviceSeriesType() bool`

HasDeviceSeriesType returns a boolean if a field has been set.

### GetFirmwareVersion

`func (o *CableTestDeviceOpenApiVO) GetFirmwareVersion() string`

GetFirmwareVersion returns the FirmwareVersion field if non-nil, zero value otherwise.

### GetFirmwareVersionOk

`func (o *CableTestDeviceOpenApiVO) GetFirmwareVersionOk() (*string, bool)`

GetFirmwareVersionOk returns a tuple with the FirmwareVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirmwareVersion

`func (o *CableTestDeviceOpenApiVO) SetFirmwareVersion(v string)`

SetFirmwareVersion sets FirmwareVersion field to given value.

### HasFirmwareVersion

`func (o *CableTestDeviceOpenApiVO) HasFirmwareVersion() bool`

HasFirmwareVersion returns a boolean if a field has been set.

### GetIp

`func (o *CableTestDeviceOpenApiVO) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *CableTestDeviceOpenApiVO) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *CableTestDeviceOpenApiVO) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *CableTestDeviceOpenApiVO) HasIp() bool`

HasIp returns a boolean if a field has been set.

### GetMac

`func (o *CableTestDeviceOpenApiVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *CableTestDeviceOpenApiVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *CableTestDeviceOpenApiVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *CableTestDeviceOpenApiVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *CableTestDeviceOpenApiVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *CableTestDeviceOpenApiVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *CableTestDeviceOpenApiVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *CableTestDeviceOpenApiVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *CableTestDeviceOpenApiVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *CableTestDeviceOpenApiVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *CableTestDeviceOpenApiVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *CableTestDeviceOpenApiVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *CableTestDeviceOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CableTestDeviceOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CableTestDeviceOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CableTestDeviceOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetShowModel

`func (o *CableTestDeviceOpenApiVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *CableTestDeviceOpenApiVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *CableTestDeviceOpenApiVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *CableTestDeviceOpenApiVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetStackId

`func (o *CableTestDeviceOpenApiVO) GetStackId() string`

GetStackId returns the StackId field if non-nil, zero value otherwise.

### GetStackIdOk

`func (o *CableTestDeviceOpenApiVO) GetStackIdOk() (*string, bool)`

GetStackIdOk returns a tuple with the StackId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackId

`func (o *CableTestDeviceOpenApiVO) SetStackId(v string)`

SetStackId sets StackId field to given value.

### HasStackId

`func (o *CableTestDeviceOpenApiVO) HasStackId() bool`

HasStackId returns a boolean if a field has been set.

### GetSupportCableTest

`func (o *CableTestDeviceOpenApiVO) GetSupportCableTest() bool`

GetSupportCableTest returns the SupportCableTest field if non-nil, zero value otherwise.

### GetSupportCableTestOk

`func (o *CableTestDeviceOpenApiVO) GetSupportCableTestOk() (*bool, bool)`

GetSupportCableTestOk returns a tuple with the SupportCableTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCableTest

`func (o *CableTestDeviceOpenApiVO) SetSupportCableTest(v bool)`

SetSupportCableTest sets SupportCableTest field to given value.

### HasSupportCableTest

`func (o *CableTestDeviceOpenApiVO) HasSupportCableTest() bool`

HasSupportCableTest returns a boolean if a field has been set.

### GetType

`func (o *CableTestDeviceOpenApiVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CableTestDeviceOpenApiVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CableTestDeviceOpenApiVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CableTestDeviceOpenApiVO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



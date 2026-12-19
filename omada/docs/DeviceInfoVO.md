# DeviceInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mac** | Pointer to **string** | MAC address | [optional] 
**Model** | Pointer to **string** | Model of device, valid when type is device. | [optional] 
**ModelVersion** | Pointer to **string** | Model version of device, valid when type is device. | [optional] 
**Name** | Pointer to **string** | Name | [optional] 
**ShowModel** | Pointer to **string** | Model complex shown in the front end. | [optional] 
**Type** | Pointer to **string** | Type, client or device. | [optional] 

## Methods

### NewDeviceInfoVO

`func NewDeviceInfoVO() *DeviceInfoVO`

NewDeviceInfoVO instantiates a new DeviceInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceInfoVOWithDefaults

`func NewDeviceInfoVOWithDefaults() *DeviceInfoVO`

NewDeviceInfoVOWithDefaults instantiates a new DeviceInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMac

`func (o *DeviceInfoVO) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *DeviceInfoVO) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *DeviceInfoVO) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *DeviceInfoVO) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetModel

`func (o *DeviceInfoVO) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *DeviceInfoVO) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *DeviceInfoVO) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *DeviceInfoVO) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetModelVersion

`func (o *DeviceInfoVO) GetModelVersion() string`

GetModelVersion returns the ModelVersion field if non-nil, zero value otherwise.

### GetModelVersionOk

`func (o *DeviceInfoVO) GetModelVersionOk() (*string, bool)`

GetModelVersionOk returns a tuple with the ModelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelVersion

`func (o *DeviceInfoVO) SetModelVersion(v string)`

SetModelVersion sets ModelVersion field to given value.

### HasModelVersion

`func (o *DeviceInfoVO) HasModelVersion() bool`

HasModelVersion returns a boolean if a field has been set.

### GetName

`func (o *DeviceInfoVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DeviceInfoVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DeviceInfoVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DeviceInfoVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetShowModel

`func (o *DeviceInfoVO) GetShowModel() string`

GetShowModel returns the ShowModel field if non-nil, zero value otherwise.

### GetShowModelOk

`func (o *DeviceInfoVO) GetShowModelOk() (*string, bool)`

GetShowModelOk returns a tuple with the ShowModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowModel

`func (o *DeviceInfoVO) SetShowModel(v string)`

SetShowModel sets ShowModel field to given value.

### HasShowModel

`func (o *DeviceInfoVO) HasShowModel() bool`

HasShowModel returns a boolean if a field has been set.

### GetType

`func (o *DeviceInfoVO) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeviceInfoVO) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeviceInfoVO) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DeviceInfoVO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



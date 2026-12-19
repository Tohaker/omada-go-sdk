# ModifyResourceControlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Advertise** | Pointer to **bool** | Enable Resource Advertise or not. | [optional] 
**Devices** | Pointer to [**ModifyDeviceControlVO**](ModifyDeviceControlVO.md) | Devices access control | [optional] 
**Enable** | **bool** | Enable Access Control or not. | 
**LanNetworks** | Pointer to [**ModifyLanControlVO**](ModifyLanControlVO.md) | LanNetwork access control. | [optional] 

## Methods

### NewModifyResourceControlVO

`func NewModifyResourceControlVO(enable bool, ) *ModifyResourceControlVO`

NewModifyResourceControlVO instantiates a new ModifyResourceControlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModifyResourceControlVOWithDefaults

`func NewModifyResourceControlVOWithDefaults() *ModifyResourceControlVO`

NewModifyResourceControlVOWithDefaults instantiates a new ModifyResourceControlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvertise

`func (o *ModifyResourceControlVO) GetAdvertise() bool`

GetAdvertise returns the Advertise field if non-nil, zero value otherwise.

### GetAdvertiseOk

`func (o *ModifyResourceControlVO) GetAdvertiseOk() (*bool, bool)`

GetAdvertiseOk returns a tuple with the Advertise field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvertise

`func (o *ModifyResourceControlVO) SetAdvertise(v bool)`

SetAdvertise sets Advertise field to given value.

### HasAdvertise

`func (o *ModifyResourceControlVO) HasAdvertise() bool`

HasAdvertise returns a boolean if a field has been set.

### GetDevices

`func (o *ModifyResourceControlVO) GetDevices() ModifyDeviceControlVO`

GetDevices returns the Devices field if non-nil, zero value otherwise.

### GetDevicesOk

`func (o *ModifyResourceControlVO) GetDevicesOk() (*ModifyDeviceControlVO, bool)`

GetDevicesOk returns a tuple with the Devices field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevices

`func (o *ModifyResourceControlVO) SetDevices(v ModifyDeviceControlVO)`

SetDevices sets Devices field to given value.

### HasDevices

`func (o *ModifyResourceControlVO) HasDevices() bool`

HasDevices returns a boolean if a field has been set.

### GetEnable

`func (o *ModifyResourceControlVO) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *ModifyResourceControlVO) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *ModifyResourceControlVO) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetLanNetworks

`func (o *ModifyResourceControlVO) GetLanNetworks() ModifyLanControlVO`

GetLanNetworks returns the LanNetworks field if non-nil, zero value otherwise.

### GetLanNetworksOk

`func (o *ModifyResourceControlVO) GetLanNetworksOk() (*ModifyLanControlVO, bool)`

GetLanNetworksOk returns a tuple with the LanNetworks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetworks

`func (o *ModifyResourceControlVO) SetLanNetworks(v ModifyLanControlVO)`

SetLanNetworks sets LanNetworks field to given value.

### HasLanNetworks

`func (o *ModifyResourceControlVO) HasLanNetworks() bool`

HasLanNetworks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



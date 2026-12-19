# ResourceControlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Advertise** | Pointer to **bool** | Enable Resource Advertise or not. | [optional] 
**DeviceControl** | Pointer to [**DeviceControlVO**](DeviceControlVO.md) | Device(Client) access control. | [optional] 
**Enable** | Pointer to **bool** | Enable Access Control or not. | [optional] 
**LanNetworkControl** | Pointer to [**LanNetworkControlVO**](LanNetworkControlVO.md) | Lan Network access control | [optional] 

## Methods

### NewResourceControlVO

`func NewResourceControlVO() *ResourceControlVO`

NewResourceControlVO instantiates a new ResourceControlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResourceControlVOWithDefaults

`func NewResourceControlVOWithDefaults() *ResourceControlVO`

NewResourceControlVOWithDefaults instantiates a new ResourceControlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdvertise

`func (o *ResourceControlVO) GetAdvertise() bool`

GetAdvertise returns the Advertise field if non-nil, zero value otherwise.

### GetAdvertiseOk

`func (o *ResourceControlVO) GetAdvertiseOk() (*bool, bool)`

GetAdvertiseOk returns a tuple with the Advertise field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvertise

`func (o *ResourceControlVO) SetAdvertise(v bool)`

SetAdvertise sets Advertise field to given value.

### HasAdvertise

`func (o *ResourceControlVO) HasAdvertise() bool`

HasAdvertise returns a boolean if a field has been set.

### GetDeviceControl

`func (o *ResourceControlVO) GetDeviceControl() DeviceControlVO`

GetDeviceControl returns the DeviceControl field if non-nil, zero value otherwise.

### GetDeviceControlOk

`func (o *ResourceControlVO) GetDeviceControlOk() (*DeviceControlVO, bool)`

GetDeviceControlOk returns a tuple with the DeviceControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceControl

`func (o *ResourceControlVO) SetDeviceControl(v DeviceControlVO)`

SetDeviceControl sets DeviceControl field to given value.

### HasDeviceControl

`func (o *ResourceControlVO) HasDeviceControl() bool`

HasDeviceControl returns a boolean if a field has been set.

### GetEnable

`func (o *ResourceControlVO) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *ResourceControlVO) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *ResourceControlVO) SetEnable(v bool)`

SetEnable sets Enable field to given value.

### HasEnable

`func (o *ResourceControlVO) HasEnable() bool`

HasEnable returns a boolean if a field has been set.

### GetLanNetworkControl

`func (o *ResourceControlVO) GetLanNetworkControl() LanNetworkControlVO`

GetLanNetworkControl returns the LanNetworkControl field if non-nil, zero value otherwise.

### GetLanNetworkControlOk

`func (o *ResourceControlVO) GetLanNetworkControlOk() (*LanNetworkControlVO, bool)`

GetLanNetworkControlOk returns a tuple with the LanNetworkControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetworkControl

`func (o *ResourceControlVO) SetLanNetworkControl(v LanNetworkControlVO)`

SetLanNetworkControl sets LanNetworkControl field to given value.

### HasLanNetworkControl

`func (o *ResourceControlVO) HasLanNetworkControl() bool`

HasLanNetworkControl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# DeviceAccountSettingVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | **string** | Device management account password. Visible ASCII, between 1 and 64 characters. | 
**Username** | **string** | Device management account username. Visible ASCII, between 1 and 64 characters. | 

## Methods

### NewDeviceAccountSettingVO

`func NewDeviceAccountSettingVO(password string, username string, ) *DeviceAccountSettingVO`

NewDeviceAccountSettingVO instantiates a new DeviceAccountSettingVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceAccountSettingVOWithDefaults

`func NewDeviceAccountSettingVOWithDefaults() *DeviceAccountSettingVO`

NewDeviceAccountSettingVOWithDefaults instantiates a new DeviceAccountSettingVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *DeviceAccountSettingVO) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *DeviceAccountSettingVO) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *DeviceAccountSettingVO) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetUsername

`func (o *DeviceAccountSettingVO) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *DeviceAccountSettingVO) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *DeviceAccountSettingVO) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



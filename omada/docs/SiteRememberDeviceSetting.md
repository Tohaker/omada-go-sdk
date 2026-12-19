# SiteRememberDeviceSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Remember** | Pointer to **bool** | Site remember device. true: the site remembers devices; false: the site does not remember devices. | [optional] 

## Methods

### NewSiteRememberDeviceSetting

`func NewSiteRememberDeviceSetting() *SiteRememberDeviceSetting`

NewSiteRememberDeviceSetting instantiates a new SiteRememberDeviceSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSiteRememberDeviceSettingWithDefaults

`func NewSiteRememberDeviceSettingWithDefaults() *SiteRememberDeviceSetting`

NewSiteRememberDeviceSettingWithDefaults instantiates a new SiteRememberDeviceSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRemember

`func (o *SiteRememberDeviceSetting) GetRemember() bool`

GetRemember returns the Remember field if non-nil, zero value otherwise.

### GetRememberOk

`func (o *SiteRememberDeviceSetting) GetRememberOk() (*bool, bool)`

GetRememberOk returns a tuple with the Remember field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemember

`func (o *SiteRememberDeviceSetting) SetRemember(v bool)`

SetRemember sets Remember field to given value.

### HasRemember

`func (o *SiteRememberDeviceSetting) HasRemember() bool`

HasRemember returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



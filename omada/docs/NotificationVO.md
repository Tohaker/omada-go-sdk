# NotificationVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppNotification** | Pointer to **bool** | Whether to notify the App when devices go online or offline (CBC only). | [optional] 
**DevicesNotification** | Pointer to **bool** | Whether to enable device event notifications. | [optional] 

## Methods

### NewNotificationVO

`func NewNotificationVO() *NotificationVO`

NewNotificationVO instantiates a new NotificationVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationVOWithDefaults

`func NewNotificationVOWithDefaults() *NotificationVO`

NewNotificationVOWithDefaults instantiates a new NotificationVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppNotification

`func (o *NotificationVO) GetAppNotification() bool`

GetAppNotification returns the AppNotification field if non-nil, zero value otherwise.

### GetAppNotificationOk

`func (o *NotificationVO) GetAppNotificationOk() (*bool, bool)`

GetAppNotificationOk returns a tuple with the AppNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppNotification

`func (o *NotificationVO) SetAppNotification(v bool)`

SetAppNotification sets AppNotification field to given value.

### HasAppNotification

`func (o *NotificationVO) HasAppNotification() bool`

HasAppNotification returns a boolean if a field has been set.

### GetDevicesNotification

`func (o *NotificationVO) GetDevicesNotification() bool`

GetDevicesNotification returns the DevicesNotification field if non-nil, zero value otherwise.

### GetDevicesNotificationOk

`func (o *NotificationVO) GetDevicesNotificationOk() (*bool, bool)`

GetDevicesNotificationOk returns a tuple with the DevicesNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDevicesNotification

`func (o *NotificationVO) SetDevicesNotification(v bool)`

SetDevicesNotification sets DevicesNotification field to given value.

### HasDevicesNotification

`func (o *NotificationVO) HasDevicesNotification() bool`

HasDevicesNotification returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# DeviceAccessManagementVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppDiscovery** | Pointer to **bool** | Device app management discovery switch, default to true. | [optional] 
**WebControlHttp** | Pointer to **bool** | Web Control HTTP access switch, default to true. | [optional] 
**WebControlHttps** | Pointer to **bool** | Web Control HTTPS access switch, default to true. | [optional] 

## Methods

### NewDeviceAccessManagementVO

`func NewDeviceAccessManagementVO() *DeviceAccessManagementVO`

NewDeviceAccessManagementVO instantiates a new DeviceAccessManagementVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceAccessManagementVOWithDefaults

`func NewDeviceAccessManagementVOWithDefaults() *DeviceAccessManagementVO`

NewDeviceAccessManagementVOWithDefaults instantiates a new DeviceAccessManagementVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppDiscovery

`func (o *DeviceAccessManagementVO) GetAppDiscovery() bool`

GetAppDiscovery returns the AppDiscovery field if non-nil, zero value otherwise.

### GetAppDiscoveryOk

`func (o *DeviceAccessManagementVO) GetAppDiscoveryOk() (*bool, bool)`

GetAppDiscoveryOk returns a tuple with the AppDiscovery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppDiscovery

`func (o *DeviceAccessManagementVO) SetAppDiscovery(v bool)`

SetAppDiscovery sets AppDiscovery field to given value.

### HasAppDiscovery

`func (o *DeviceAccessManagementVO) HasAppDiscovery() bool`

HasAppDiscovery returns a boolean if a field has been set.

### GetWebControlHttp

`func (o *DeviceAccessManagementVO) GetWebControlHttp() bool`

GetWebControlHttp returns the WebControlHttp field if non-nil, zero value otherwise.

### GetWebControlHttpOk

`func (o *DeviceAccessManagementVO) GetWebControlHttpOk() (*bool, bool)`

GetWebControlHttpOk returns a tuple with the WebControlHttp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebControlHttp

`func (o *DeviceAccessManagementVO) SetWebControlHttp(v bool)`

SetWebControlHttp sets WebControlHttp field to given value.

### HasWebControlHttp

`func (o *DeviceAccessManagementVO) HasWebControlHttp() bool`

HasWebControlHttp returns a boolean if a field has been set.

### GetWebControlHttps

`func (o *DeviceAccessManagementVO) GetWebControlHttps() bool`

GetWebControlHttps returns the WebControlHttps field if non-nil, zero value otherwise.

### GetWebControlHttpsOk

`func (o *DeviceAccessManagementVO) GetWebControlHttpsOk() (*bool, bool)`

GetWebControlHttpsOk returns a tuple with the WebControlHttps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebControlHttps

`func (o *DeviceAccessManagementVO) SetWebControlHttps(v bool)`

SetWebControlHttps sets WebControlHttps field to given value.

### HasWebControlHttps

`func (o *DeviceAccessManagementVO) HasWebControlHttps() bool`

HasWebControlHttps returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



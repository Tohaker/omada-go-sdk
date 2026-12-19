# BatchDownloadDeviceInfoRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceMacs** | Pointer to **map[string][]string** | Device MAC addresses to be downloaded, grouped by device type. The map key is the device type: ap, olt, switch, or gateway. The map value is the list of device MAC addresses of that type, for example AA-BB-CC-DD-EE-FF. Example: {\&quot;switch\&quot;: [\&quot;AA-BB-CC-DD-EE-FF\&quot;]}. | [optional] 

## Methods

### NewBatchDownloadDeviceInfoRequest

`func NewBatchDownloadDeviceInfoRequest() *BatchDownloadDeviceInfoRequest`

NewBatchDownloadDeviceInfoRequest instantiates a new BatchDownloadDeviceInfoRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchDownloadDeviceInfoRequestWithDefaults

`func NewBatchDownloadDeviceInfoRequestWithDefaults() *BatchDownloadDeviceInfoRequest`

NewBatchDownloadDeviceInfoRequestWithDefaults instantiates a new BatchDownloadDeviceInfoRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceMacs

`func (o *BatchDownloadDeviceInfoRequest) GetDeviceMacs() map[string][]string`

GetDeviceMacs returns the DeviceMacs field if non-nil, zero value otherwise.

### GetDeviceMacsOk

`func (o *BatchDownloadDeviceInfoRequest) GetDeviceMacsOk() (*map[string][]string, bool)`

GetDeviceMacsOk returns a tuple with the DeviceMacs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceMacs

`func (o *BatchDownloadDeviceInfoRequest) SetDeviceMacs(v map[string][]string)`

SetDeviceMacs sets DeviceMacs field to given value.

### HasDeviceMacs

`func (o *BatchDownloadDeviceInfoRequest) HasDeviceMacs() bool`

HasDeviceMacs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



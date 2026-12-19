# HardWareUpgradeStatusResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadProgress** | Pointer to **string** | This value exists only when the current upgradeStatus is 1, indicating the download progress. | [optional] 
**RebootTime** | Pointer to **string** | The estimated time required for restart, measured in seconds. | [optional] 
**UpgradeStatus** | Pointer to **int32** | The upgrade status of the hardware controller. 0: Upgrade has not started yet; 1: Firmware download in progress; 2: Firmware download completed; 3: Firmware validity verification in progress; After the firmware validity check is completed, wait for the upgrade. 5: Firmware upgrade in progress; 6: Firmware download failed. | [optional] 
**UpgradeTime** | Pointer to **string** | The estimated time required for the upgrade, measured in seconds. | [optional] 

## Methods

### NewHardWareUpgradeStatusResponse

`func NewHardWareUpgradeStatusResponse() *HardWareUpgradeStatusResponse`

NewHardWareUpgradeStatusResponse instantiates a new HardWareUpgradeStatusResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHardWareUpgradeStatusResponseWithDefaults

`func NewHardWareUpgradeStatusResponseWithDefaults() *HardWareUpgradeStatusResponse`

NewHardWareUpgradeStatusResponseWithDefaults instantiates a new HardWareUpgradeStatusResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadProgress

`func (o *HardWareUpgradeStatusResponse) GetDownloadProgress() string`

GetDownloadProgress returns the DownloadProgress field if non-nil, zero value otherwise.

### GetDownloadProgressOk

`func (o *HardWareUpgradeStatusResponse) GetDownloadProgressOk() (*string, bool)`

GetDownloadProgressOk returns a tuple with the DownloadProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadProgress

`func (o *HardWareUpgradeStatusResponse) SetDownloadProgress(v string)`

SetDownloadProgress sets DownloadProgress field to given value.

### HasDownloadProgress

`func (o *HardWareUpgradeStatusResponse) HasDownloadProgress() bool`

HasDownloadProgress returns a boolean if a field has been set.

### GetRebootTime

`func (o *HardWareUpgradeStatusResponse) GetRebootTime() string`

GetRebootTime returns the RebootTime field if non-nil, zero value otherwise.

### GetRebootTimeOk

`func (o *HardWareUpgradeStatusResponse) GetRebootTimeOk() (*string, bool)`

GetRebootTimeOk returns a tuple with the RebootTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRebootTime

`func (o *HardWareUpgradeStatusResponse) SetRebootTime(v string)`

SetRebootTime sets RebootTime field to given value.

### HasRebootTime

`func (o *HardWareUpgradeStatusResponse) HasRebootTime() bool`

HasRebootTime returns a boolean if a field has been set.

### GetUpgradeStatus

`func (o *HardWareUpgradeStatusResponse) GetUpgradeStatus() int32`

GetUpgradeStatus returns the UpgradeStatus field if non-nil, zero value otherwise.

### GetUpgradeStatusOk

`func (o *HardWareUpgradeStatusResponse) GetUpgradeStatusOk() (*int32, bool)`

GetUpgradeStatusOk returns a tuple with the UpgradeStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeStatus

`func (o *HardWareUpgradeStatusResponse) SetUpgradeStatus(v int32)`

SetUpgradeStatus sets UpgradeStatus field to given value.

### HasUpgradeStatus

`func (o *HardWareUpgradeStatusResponse) HasUpgradeStatus() bool`

HasUpgradeStatus returns a boolean if a field has been set.

### GetUpgradeTime

`func (o *HardWareUpgradeStatusResponse) GetUpgradeTime() string`

GetUpgradeTime returns the UpgradeTime field if non-nil, zero value otherwise.

### GetUpgradeTimeOk

`func (o *HardWareUpgradeStatusResponse) GetUpgradeTimeOk() (*string, bool)`

GetUpgradeTimeOk returns a tuple with the UpgradeTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpgradeTime

`func (o *HardWareUpgradeStatusResponse) SetUpgradeTime(v string)`

SetUpgradeTime sets UpgradeTime field to given value.

### HasUpgradeTime

`func (o *HardWareUpgradeStatusResponse) HasUpgradeTime() bool`

HasUpgradeTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



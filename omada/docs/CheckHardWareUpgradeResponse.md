# CheckHardWareUpgradeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentControllerVersion** | Pointer to **string** | The version number of the current Controller. | [optional] 
**CurrentVersion** | Pointer to **string** | The version number of the current firmware. | [optional] 
**FwReleaseLog** | Pointer to **string** | The release log of the latest firmware version. | [optional] 
**LatestVersion** | Pointer to **string** | The version number of the latest firmware version. | [optional] 
**Update** | Pointer to **bool** | An indicator indicating whether it can be upgraded. true: Not the latest version. Upgrade is required. flase: It&#39;s already the latest version and no upgrade is needed. | [optional] 

## Methods

### NewCheckHardWareUpgradeResponse

`func NewCheckHardWareUpgradeResponse() *CheckHardWareUpgradeResponse`

NewCheckHardWareUpgradeResponse instantiates a new CheckHardWareUpgradeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCheckHardWareUpgradeResponseWithDefaults

`func NewCheckHardWareUpgradeResponseWithDefaults() *CheckHardWareUpgradeResponse`

NewCheckHardWareUpgradeResponseWithDefaults instantiates a new CheckHardWareUpgradeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentControllerVersion

`func (o *CheckHardWareUpgradeResponse) GetCurrentControllerVersion() string`

GetCurrentControllerVersion returns the CurrentControllerVersion field if non-nil, zero value otherwise.

### GetCurrentControllerVersionOk

`func (o *CheckHardWareUpgradeResponse) GetCurrentControllerVersionOk() (*string, bool)`

GetCurrentControllerVersionOk returns a tuple with the CurrentControllerVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentControllerVersion

`func (o *CheckHardWareUpgradeResponse) SetCurrentControllerVersion(v string)`

SetCurrentControllerVersion sets CurrentControllerVersion field to given value.

### HasCurrentControllerVersion

`func (o *CheckHardWareUpgradeResponse) HasCurrentControllerVersion() bool`

HasCurrentControllerVersion returns a boolean if a field has been set.

### GetCurrentVersion

`func (o *CheckHardWareUpgradeResponse) GetCurrentVersion() string`

GetCurrentVersion returns the CurrentVersion field if non-nil, zero value otherwise.

### GetCurrentVersionOk

`func (o *CheckHardWareUpgradeResponse) GetCurrentVersionOk() (*string, bool)`

GetCurrentVersionOk returns a tuple with the CurrentVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentVersion

`func (o *CheckHardWareUpgradeResponse) SetCurrentVersion(v string)`

SetCurrentVersion sets CurrentVersion field to given value.

### HasCurrentVersion

`func (o *CheckHardWareUpgradeResponse) HasCurrentVersion() bool`

HasCurrentVersion returns a boolean if a field has been set.

### GetFwReleaseLog

`func (o *CheckHardWareUpgradeResponse) GetFwReleaseLog() string`

GetFwReleaseLog returns the FwReleaseLog field if non-nil, zero value otherwise.

### GetFwReleaseLogOk

`func (o *CheckHardWareUpgradeResponse) GetFwReleaseLogOk() (*string, bool)`

GetFwReleaseLogOk returns a tuple with the FwReleaseLog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFwReleaseLog

`func (o *CheckHardWareUpgradeResponse) SetFwReleaseLog(v string)`

SetFwReleaseLog sets FwReleaseLog field to given value.

### HasFwReleaseLog

`func (o *CheckHardWareUpgradeResponse) HasFwReleaseLog() bool`

HasFwReleaseLog returns a boolean if a field has been set.

### GetLatestVersion

`func (o *CheckHardWareUpgradeResponse) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *CheckHardWareUpgradeResponse) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *CheckHardWareUpgradeResponse) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.

### HasLatestVersion

`func (o *CheckHardWareUpgradeResponse) HasLatestVersion() bool`

HasLatestVersion returns a boolean if a field has been set.

### GetUpdate

`func (o *CheckHardWareUpgradeResponse) GetUpdate() bool`

GetUpdate returns the Update field if non-nil, zero value otherwise.

### GetUpdateOk

`func (o *CheckHardWareUpgradeResponse) GetUpdateOk() (*bool, bool)`

GetUpdateOk returns a tuple with the Update field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdate

`func (o *CheckHardWareUpgradeResponse) SetUpdate(v bool)`

SetUpdate sets Update field to given value.

### HasUpdate

`func (o *CheckHardWareUpgradeResponse) HasUpdate() bool`

HasUpdate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



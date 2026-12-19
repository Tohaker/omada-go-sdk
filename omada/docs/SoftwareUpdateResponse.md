# SoftwareUpdateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | Pointer to **int32** | Channel should be a value as follows: 0: stable; 1: Release Candidate(RC); 2: Beta | [optional] 
**DownloadUrl** | Pointer to **string** | Download url of new version | [optional] 
**LatestVersion** | Pointer to **string** | Latest version | [optional] 
**ReleaseLog** | Pointer to **string** | Release log of new version | [optional] 
**Update** | Pointer to **bool** | Update should be a value as follows: true: A new version is available for upgrade; false or null: running the latest version; | [optional] 

## Methods

### NewSoftwareUpdateResponse

`func NewSoftwareUpdateResponse() *SoftwareUpdateResponse`

NewSoftwareUpdateResponse instantiates a new SoftwareUpdateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSoftwareUpdateResponseWithDefaults

`func NewSoftwareUpdateResponseWithDefaults() *SoftwareUpdateResponse`

NewSoftwareUpdateResponseWithDefaults instantiates a new SoftwareUpdateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *SoftwareUpdateResponse) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *SoftwareUpdateResponse) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *SoftwareUpdateResponse) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *SoftwareUpdateResponse) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetDownloadUrl

`func (o *SoftwareUpdateResponse) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *SoftwareUpdateResponse) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *SoftwareUpdateResponse) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.

### HasDownloadUrl

`func (o *SoftwareUpdateResponse) HasDownloadUrl() bool`

HasDownloadUrl returns a boolean if a field has been set.

### GetLatestVersion

`func (o *SoftwareUpdateResponse) GetLatestVersion() string`

GetLatestVersion returns the LatestVersion field if non-nil, zero value otherwise.

### GetLatestVersionOk

`func (o *SoftwareUpdateResponse) GetLatestVersionOk() (*string, bool)`

GetLatestVersionOk returns a tuple with the LatestVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestVersion

`func (o *SoftwareUpdateResponse) SetLatestVersion(v string)`

SetLatestVersion sets LatestVersion field to given value.

### HasLatestVersion

`func (o *SoftwareUpdateResponse) HasLatestVersion() bool`

HasLatestVersion returns a boolean if a field has been set.

### GetReleaseLog

`func (o *SoftwareUpdateResponse) GetReleaseLog() string`

GetReleaseLog returns the ReleaseLog field if non-nil, zero value otherwise.

### GetReleaseLogOk

`func (o *SoftwareUpdateResponse) GetReleaseLogOk() (*string, bool)`

GetReleaseLogOk returns a tuple with the ReleaseLog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleaseLog

`func (o *SoftwareUpdateResponse) SetReleaseLog(v string)`

SetReleaseLog sets ReleaseLog field to given value.

### HasReleaseLog

`func (o *SoftwareUpdateResponse) HasReleaseLog() bool`

HasReleaseLog returns a boolean if a field has been set.

### GetUpdate

`func (o *SoftwareUpdateResponse) GetUpdate() bool`

GetUpdate returns the Update field if non-nil, zero value otherwise.

### GetUpdateOk

`func (o *SoftwareUpdateResponse) GetUpdateOk() (*bool, bool)`

GetUpdateOk returns a tuple with the Update field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdate

`func (o *SoftwareUpdateResponse) SetUpdate(v bool)`

SetUpdate sets Update field to given value.

### HasUpdate

`func (o *SoftwareUpdateResponse) HasUpdate() bool`

HasUpdate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



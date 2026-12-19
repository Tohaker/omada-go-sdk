# CloudBackupFileBasicOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupId** | Pointer to **string** | Cloud backup ID | [optional] 
**BackupSource** | Pointer to **int32** | Backup source: 0 for MANUAL and 1 for SCHEDULER | [optional] 
**BackupTime** | Pointer to **int64** | Backup timestamp in milliseconds. unit: millisecond | [optional] 
**BackupType** | Pointer to **int32** | Backup type: 0 for MANUAL_CONFIG, 2 for AUTO_CONFIG | [optional] 
**FileName** | Pointer to **string** | Cloud backup file name | [optional] 
**FileSize** | Pointer to **int64** | File size in bytes | [optional] 
**UserName** | Pointer to **string** | User name | [optional] 

## Methods

### NewCloudBackupFileBasicOpenApiVO

`func NewCloudBackupFileBasicOpenApiVO() *CloudBackupFileBasicOpenApiVO`

NewCloudBackupFileBasicOpenApiVO instantiates a new CloudBackupFileBasicOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudBackupFileBasicOpenApiVOWithDefaults

`func NewCloudBackupFileBasicOpenApiVOWithDefaults() *CloudBackupFileBasicOpenApiVO`

NewCloudBackupFileBasicOpenApiVOWithDefaults instantiates a new CloudBackupFileBasicOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupId

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupId() string`

GetBackupId returns the BackupId field if non-nil, zero value otherwise.

### GetBackupIdOk

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupIdOk() (*string, bool)`

GetBackupIdOk returns a tuple with the BackupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupId

`func (o *CloudBackupFileBasicOpenApiVO) SetBackupId(v string)`

SetBackupId sets BackupId field to given value.

### HasBackupId

`func (o *CloudBackupFileBasicOpenApiVO) HasBackupId() bool`

HasBackupId returns a boolean if a field has been set.

### GetBackupSource

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupSource() int32`

GetBackupSource returns the BackupSource field if non-nil, zero value otherwise.

### GetBackupSourceOk

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupSourceOk() (*int32, bool)`

GetBackupSourceOk returns a tuple with the BackupSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupSource

`func (o *CloudBackupFileBasicOpenApiVO) SetBackupSource(v int32)`

SetBackupSource sets BackupSource field to given value.

### HasBackupSource

`func (o *CloudBackupFileBasicOpenApiVO) HasBackupSource() bool`

HasBackupSource returns a boolean if a field has been set.

### GetBackupTime

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupTime() int64`

GetBackupTime returns the BackupTime field if non-nil, zero value otherwise.

### GetBackupTimeOk

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupTimeOk() (*int64, bool)`

GetBackupTimeOk returns a tuple with the BackupTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupTime

`func (o *CloudBackupFileBasicOpenApiVO) SetBackupTime(v int64)`

SetBackupTime sets BackupTime field to given value.

### HasBackupTime

`func (o *CloudBackupFileBasicOpenApiVO) HasBackupTime() bool`

HasBackupTime returns a boolean if a field has been set.

### GetBackupType

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupType() int32`

GetBackupType returns the BackupType field if non-nil, zero value otherwise.

### GetBackupTypeOk

`func (o *CloudBackupFileBasicOpenApiVO) GetBackupTypeOk() (*int32, bool)`

GetBackupTypeOk returns a tuple with the BackupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupType

`func (o *CloudBackupFileBasicOpenApiVO) SetBackupType(v int32)`

SetBackupType sets BackupType field to given value.

### HasBackupType

`func (o *CloudBackupFileBasicOpenApiVO) HasBackupType() bool`

HasBackupType returns a boolean if a field has been set.

### GetFileName

`func (o *CloudBackupFileBasicOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *CloudBackupFileBasicOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *CloudBackupFileBasicOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *CloudBackupFileBasicOpenApiVO) HasFileName() bool`

HasFileName returns a boolean if a field has been set.

### GetFileSize

`func (o *CloudBackupFileBasicOpenApiVO) GetFileSize() int64`

GetFileSize returns the FileSize field if non-nil, zero value otherwise.

### GetFileSizeOk

`func (o *CloudBackupFileBasicOpenApiVO) GetFileSizeOk() (*int64, bool)`

GetFileSizeOk returns a tuple with the FileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSize

`func (o *CloudBackupFileBasicOpenApiVO) SetFileSize(v int64)`

SetFileSize sets FileSize field to given value.

### HasFileSize

`func (o *CloudBackupFileBasicOpenApiVO) HasFileSize() bool`

HasFileSize returns a boolean if a field has been set.

### GetUserName

`func (o *CloudBackupFileBasicOpenApiVO) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *CloudBackupFileBasicOpenApiVO) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *CloudBackupFileBasicOpenApiVO) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *CloudBackupFileBasicOpenApiVO) HasUserName() bool`

HasUserName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



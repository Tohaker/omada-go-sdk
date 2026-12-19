# BackupFileInfoOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupServerSource** | Pointer to **int32** | file backup source: 0 for File Server, 1 for Cloud Server (Cloud Based Controller only), 2 for Local Disk (Local Controller only), 3 for Cloud Backup (Local Controller only) | [optional] 
**BackupSource** | Pointer to **int32** | file backup generate source: 0 for Manual, 1 for Scheduler | [optional] 
**BackupTime** | Pointer to **int64** | backup time. unit: millisecond | [optional] 
**FileId** | Pointer to **string** | file ID | [optional] 
**FileLocation** | Pointer to **string** | file location | [optional] 
**FileName** | Pointer to **string** | file name | [optional] 
**FileSize** | Pointer to **int64** | file size in bytes | [optional] 
**Protocol** | Pointer to **string** | file transfer protocol for file server scenario (backupServerSource&#x3D;1), e.g., FTP, TFTP, SFTP, SCP | [optional] 
**RestoreSupport** | Pointer to **bool** | whether restore is supported | [optional] 
**UserName** | Pointer to **string** | user name | [optional] 

## Methods

### NewBackupFileInfoOpenApiVO

`func NewBackupFileInfoOpenApiVO() *BackupFileInfoOpenApiVO`

NewBackupFileInfoOpenApiVO instantiates a new BackupFileInfoOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupFileInfoOpenApiVOWithDefaults

`func NewBackupFileInfoOpenApiVOWithDefaults() *BackupFileInfoOpenApiVO`

NewBackupFileInfoOpenApiVOWithDefaults instantiates a new BackupFileInfoOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupServerSource

`func (o *BackupFileInfoOpenApiVO) GetBackupServerSource() int32`

GetBackupServerSource returns the BackupServerSource field if non-nil, zero value otherwise.

### GetBackupServerSourceOk

`func (o *BackupFileInfoOpenApiVO) GetBackupServerSourceOk() (*int32, bool)`

GetBackupServerSourceOk returns a tuple with the BackupServerSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupServerSource

`func (o *BackupFileInfoOpenApiVO) SetBackupServerSource(v int32)`

SetBackupServerSource sets BackupServerSource field to given value.

### HasBackupServerSource

`func (o *BackupFileInfoOpenApiVO) HasBackupServerSource() bool`

HasBackupServerSource returns a boolean if a field has been set.

### GetBackupSource

`func (o *BackupFileInfoOpenApiVO) GetBackupSource() int32`

GetBackupSource returns the BackupSource field if non-nil, zero value otherwise.

### GetBackupSourceOk

`func (o *BackupFileInfoOpenApiVO) GetBackupSourceOk() (*int32, bool)`

GetBackupSourceOk returns a tuple with the BackupSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupSource

`func (o *BackupFileInfoOpenApiVO) SetBackupSource(v int32)`

SetBackupSource sets BackupSource field to given value.

### HasBackupSource

`func (o *BackupFileInfoOpenApiVO) HasBackupSource() bool`

HasBackupSource returns a boolean if a field has been set.

### GetBackupTime

`func (o *BackupFileInfoOpenApiVO) GetBackupTime() int64`

GetBackupTime returns the BackupTime field if non-nil, zero value otherwise.

### GetBackupTimeOk

`func (o *BackupFileInfoOpenApiVO) GetBackupTimeOk() (*int64, bool)`

GetBackupTimeOk returns a tuple with the BackupTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupTime

`func (o *BackupFileInfoOpenApiVO) SetBackupTime(v int64)`

SetBackupTime sets BackupTime field to given value.

### HasBackupTime

`func (o *BackupFileInfoOpenApiVO) HasBackupTime() bool`

HasBackupTime returns a boolean if a field has been set.

### GetFileId

`func (o *BackupFileInfoOpenApiVO) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *BackupFileInfoOpenApiVO) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *BackupFileInfoOpenApiVO) SetFileId(v string)`

SetFileId sets FileId field to given value.

### HasFileId

`func (o *BackupFileInfoOpenApiVO) HasFileId() bool`

HasFileId returns a boolean if a field has been set.

### GetFileLocation

`func (o *BackupFileInfoOpenApiVO) GetFileLocation() string`

GetFileLocation returns the FileLocation field if non-nil, zero value otherwise.

### GetFileLocationOk

`func (o *BackupFileInfoOpenApiVO) GetFileLocationOk() (*string, bool)`

GetFileLocationOk returns a tuple with the FileLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileLocation

`func (o *BackupFileInfoOpenApiVO) SetFileLocation(v string)`

SetFileLocation sets FileLocation field to given value.

### HasFileLocation

`func (o *BackupFileInfoOpenApiVO) HasFileLocation() bool`

HasFileLocation returns a boolean if a field has been set.

### GetFileName

`func (o *BackupFileInfoOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *BackupFileInfoOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *BackupFileInfoOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *BackupFileInfoOpenApiVO) HasFileName() bool`

HasFileName returns a boolean if a field has been set.

### GetFileSize

`func (o *BackupFileInfoOpenApiVO) GetFileSize() int64`

GetFileSize returns the FileSize field if non-nil, zero value otherwise.

### GetFileSizeOk

`func (o *BackupFileInfoOpenApiVO) GetFileSizeOk() (*int64, bool)`

GetFileSizeOk returns a tuple with the FileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSize

`func (o *BackupFileInfoOpenApiVO) SetFileSize(v int64)`

SetFileSize sets FileSize field to given value.

### HasFileSize

`func (o *BackupFileInfoOpenApiVO) HasFileSize() bool`

HasFileSize returns a boolean if a field has been set.

### GetProtocol

`func (o *BackupFileInfoOpenApiVO) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *BackupFileInfoOpenApiVO) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *BackupFileInfoOpenApiVO) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *BackupFileInfoOpenApiVO) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.

### GetRestoreSupport

`func (o *BackupFileInfoOpenApiVO) GetRestoreSupport() bool`

GetRestoreSupport returns the RestoreSupport field if non-nil, zero value otherwise.

### GetRestoreSupportOk

`func (o *BackupFileInfoOpenApiVO) GetRestoreSupportOk() (*bool, bool)`

GetRestoreSupportOk returns a tuple with the RestoreSupport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestoreSupport

`func (o *BackupFileInfoOpenApiVO) SetRestoreSupport(v bool)`

SetRestoreSupport sets RestoreSupport field to given value.

### HasRestoreSupport

`func (o *BackupFileInfoOpenApiVO) HasRestoreSupport() bool`

HasRestoreSupport returns a boolean if a field has been set.

### GetUserName

`func (o *BackupFileInfoOpenApiVO) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *BackupFileInfoOpenApiVO) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *BackupFileInfoOpenApiVO) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *BackupFileInfoOpenApiVO) HasUserName() bool`

HasUserName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



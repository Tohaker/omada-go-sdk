# LocalBackupFileOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileLocation** | Pointer to **string** | Absolute path of the backup file | [optional] 
**FileName** | Pointer to **string** | File name | [optional] 
**FileSize** | Pointer to **int64** | File size in bytes | [optional] 

## Methods

### NewLocalBackupFileOpenApiVO

`func NewLocalBackupFileOpenApiVO() *LocalBackupFileOpenApiVO`

NewLocalBackupFileOpenApiVO instantiates a new LocalBackupFileOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalBackupFileOpenApiVOWithDefaults

`func NewLocalBackupFileOpenApiVOWithDefaults() *LocalBackupFileOpenApiVO`

NewLocalBackupFileOpenApiVOWithDefaults instantiates a new LocalBackupFileOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileLocation

`func (o *LocalBackupFileOpenApiVO) GetFileLocation() string`

GetFileLocation returns the FileLocation field if non-nil, zero value otherwise.

### GetFileLocationOk

`func (o *LocalBackupFileOpenApiVO) GetFileLocationOk() (*string, bool)`

GetFileLocationOk returns a tuple with the FileLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileLocation

`func (o *LocalBackupFileOpenApiVO) SetFileLocation(v string)`

SetFileLocation sets FileLocation field to given value.

### HasFileLocation

`func (o *LocalBackupFileOpenApiVO) HasFileLocation() bool`

HasFileLocation returns a boolean if a field has been set.

### GetFileName

`func (o *LocalBackupFileOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *LocalBackupFileOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *LocalBackupFileOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *LocalBackupFileOpenApiVO) HasFileName() bool`

HasFileName returns a boolean if a field has been set.

### GetFileSize

`func (o *LocalBackupFileOpenApiVO) GetFileSize() int64`

GetFileSize returns the FileSize field if non-nil, zero value otherwise.

### GetFileSizeOk

`func (o *LocalBackupFileOpenApiVO) GetFileSizeOk() (*int64, bool)`

GetFileSizeOk returns a tuple with the FileSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSize

`func (o *LocalBackupFileOpenApiVO) SetFileSize(v int64)`

SetFileSize sets FileSize field to given value.

### HasFileSize

`func (o *LocalBackupFileOpenApiVO) HasFileSize() bool`

HasFileSize returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



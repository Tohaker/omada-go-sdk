# BackupSelfServerOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileId** | **string** | file ID | 
**FileLocation** | Pointer to **string** | file location. required for Local Controller | [optional] 
**FileName** | **string** | file name | 

## Methods

### NewBackupSelfServerOpenApiVO

`func NewBackupSelfServerOpenApiVO(fileId string, fileName string, ) *BackupSelfServerOpenApiVO`

NewBackupSelfServerOpenApiVO instantiates a new BackupSelfServerOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupSelfServerOpenApiVOWithDefaults

`func NewBackupSelfServerOpenApiVOWithDefaults() *BackupSelfServerOpenApiVO`

NewBackupSelfServerOpenApiVOWithDefaults instantiates a new BackupSelfServerOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileId

`func (o *BackupSelfServerOpenApiVO) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *BackupSelfServerOpenApiVO) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *BackupSelfServerOpenApiVO) SetFileId(v string)`

SetFileId sets FileId field to given value.


### GetFileLocation

`func (o *BackupSelfServerOpenApiVO) GetFileLocation() string`

GetFileLocation returns the FileLocation field if non-nil, zero value otherwise.

### GetFileLocationOk

`func (o *BackupSelfServerOpenApiVO) GetFileLocationOk() (*string, bool)`

GetFileLocationOk returns a tuple with the FileLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileLocation

`func (o *BackupSelfServerOpenApiVO) SetFileLocation(v string)`

SetFileLocation sets FileLocation field to given value.

### HasFileLocation

`func (o *BackupSelfServerOpenApiVO) HasFileLocation() bool`

HasFileLocation returns a boolean if a field has been set.

### GetFileName

`func (o *BackupSelfServerOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *BackupSelfServerOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *BackupSelfServerOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



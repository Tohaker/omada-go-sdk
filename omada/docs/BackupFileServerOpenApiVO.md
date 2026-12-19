# BackupFileServerOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileId** | **string** | file ID | 
**FileLocation** | **string** | file location | 
**Protocol** | **string** | file transfer protocol for file server scenario (backupSource&#x3D;1), e.g., FTP, TFTP, SFTP, SCP | 

## Methods

### NewBackupFileServerOpenApiVO

`func NewBackupFileServerOpenApiVO(fileId string, fileLocation string, protocol string, ) *BackupFileServerOpenApiVO`

NewBackupFileServerOpenApiVO instantiates a new BackupFileServerOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupFileServerOpenApiVOWithDefaults

`func NewBackupFileServerOpenApiVOWithDefaults() *BackupFileServerOpenApiVO`

NewBackupFileServerOpenApiVOWithDefaults instantiates a new BackupFileServerOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileId

`func (o *BackupFileServerOpenApiVO) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *BackupFileServerOpenApiVO) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *BackupFileServerOpenApiVO) SetFileId(v string)`

SetFileId sets FileId field to given value.


### GetFileLocation

`func (o *BackupFileServerOpenApiVO) GetFileLocation() string`

GetFileLocation returns the FileLocation field if non-nil, zero value otherwise.

### GetFileLocationOk

`func (o *BackupFileServerOpenApiVO) GetFileLocationOk() (*string, bool)`

GetFileLocationOk returns a tuple with the FileLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileLocation

`func (o *BackupFileServerOpenApiVO) SetFileLocation(v string)`

SetFileLocation sets FileLocation field to given value.


### GetProtocol

`func (o *BackupFileServerOpenApiVO) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *BackupFileServerOpenApiVO) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *BackupFileServerOpenApiVO) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# BackupDataFileServerOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataSheets** | Pointer to **[]string** | Data to backup, values are as follows: knowClient,omadaLog, auditLog | [optional] 
**FilePath** | Pointer to **string** | File server target backup direction. | [optional] 
**Retention** | Pointer to **int32** | Backup data retention, values are as follows: 0 :no limit others:7，30，60，90，180，365  | [optional] 
**ServerConfig** | [**FileServerOpenApiVO**](FileServerOpenApiVO.md) | File server configuration. | 

## Methods

### NewBackupDataFileServerOpenApiVO

`func NewBackupDataFileServerOpenApiVO(serverConfig FileServerOpenApiVO, ) *BackupDataFileServerOpenApiVO`

NewBackupDataFileServerOpenApiVO instantiates a new BackupDataFileServerOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupDataFileServerOpenApiVOWithDefaults

`func NewBackupDataFileServerOpenApiVOWithDefaults() *BackupDataFileServerOpenApiVO`

NewBackupDataFileServerOpenApiVOWithDefaults instantiates a new BackupDataFileServerOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataSheets

`func (o *BackupDataFileServerOpenApiVO) GetDataSheets() []string`

GetDataSheets returns the DataSheets field if non-nil, zero value otherwise.

### GetDataSheetsOk

`func (o *BackupDataFileServerOpenApiVO) GetDataSheetsOk() (*[]string, bool)`

GetDataSheetsOk returns a tuple with the DataSheets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSheets

`func (o *BackupDataFileServerOpenApiVO) SetDataSheets(v []string)`

SetDataSheets sets DataSheets field to given value.

### HasDataSheets

`func (o *BackupDataFileServerOpenApiVO) HasDataSheets() bool`

HasDataSheets returns a boolean if a field has been set.

### GetFilePath

`func (o *BackupDataFileServerOpenApiVO) GetFilePath() string`

GetFilePath returns the FilePath field if non-nil, zero value otherwise.

### GetFilePathOk

`func (o *BackupDataFileServerOpenApiVO) GetFilePathOk() (*string, bool)`

GetFilePathOk returns a tuple with the FilePath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilePath

`func (o *BackupDataFileServerOpenApiVO) SetFilePath(v string)`

SetFilePath sets FilePath field to given value.

### HasFilePath

`func (o *BackupDataFileServerOpenApiVO) HasFilePath() bool`

HasFilePath returns a boolean if a field has been set.

### GetRetention

`func (o *BackupDataFileServerOpenApiVO) GetRetention() int32`

GetRetention returns the Retention field if non-nil, zero value otherwise.

### GetRetentionOk

`func (o *BackupDataFileServerOpenApiVO) GetRetentionOk() (*int32, bool)`

GetRetentionOk returns a tuple with the Retention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetention

`func (o *BackupDataFileServerOpenApiVO) SetRetention(v int32)`

SetRetention sets Retention field to given value.

### HasRetention

`func (o *BackupDataFileServerOpenApiVO) HasRetention() bool`

HasRetention returns a boolean if a field has been set.

### GetServerConfig

`func (o *BackupDataFileServerOpenApiVO) GetServerConfig() FileServerOpenApiVO`

GetServerConfig returns the ServerConfig field if non-nil, zero value otherwise.

### GetServerConfigOk

`func (o *BackupDataFileServerOpenApiVO) GetServerConfigOk() (*FileServerOpenApiVO, bool)`

GetServerConfigOk returns a tuple with the ServerConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerConfig

`func (o *BackupDataFileServerOpenApiVO) SetServerConfig(v FileServerOpenApiVO)`

SetServerConfig sets ServerConfig field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



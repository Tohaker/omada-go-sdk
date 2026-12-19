# CloudBackupFileListOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Files** | Pointer to [**[]CloudBackupFileBasicOpenApiVO**](CloudBackupFileBasicOpenApiVO.md) | Cloud backup file list | [optional] 
**MaxCount** | Pointer to **int32** | Maximum number of retained cloud backup files | [optional] 
**Total** | Pointer to **int32** | Total number of cloud backup files | [optional] 

## Methods

### NewCloudBackupFileListOpenApiVO

`func NewCloudBackupFileListOpenApiVO() *CloudBackupFileListOpenApiVO`

NewCloudBackupFileListOpenApiVO instantiates a new CloudBackupFileListOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudBackupFileListOpenApiVOWithDefaults

`func NewCloudBackupFileListOpenApiVOWithDefaults() *CloudBackupFileListOpenApiVO`

NewCloudBackupFileListOpenApiVOWithDefaults instantiates a new CloudBackupFileListOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFiles

`func (o *CloudBackupFileListOpenApiVO) GetFiles() []CloudBackupFileBasicOpenApiVO`

GetFiles returns the Files field if non-nil, zero value otherwise.

### GetFilesOk

`func (o *CloudBackupFileListOpenApiVO) GetFilesOk() (*[]CloudBackupFileBasicOpenApiVO, bool)`

GetFilesOk returns a tuple with the Files field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFiles

`func (o *CloudBackupFileListOpenApiVO) SetFiles(v []CloudBackupFileBasicOpenApiVO)`

SetFiles sets Files field to given value.

### HasFiles

`func (o *CloudBackupFileListOpenApiVO) HasFiles() bool`

HasFiles returns a boolean if a field has been set.

### GetMaxCount

`func (o *CloudBackupFileListOpenApiVO) GetMaxCount() int32`

GetMaxCount returns the MaxCount field if non-nil, zero value otherwise.

### GetMaxCountOk

`func (o *CloudBackupFileListOpenApiVO) GetMaxCountOk() (*int32, bool)`

GetMaxCountOk returns a tuple with the MaxCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxCount

`func (o *CloudBackupFileListOpenApiVO) SetMaxCount(v int32)`

SetMaxCount sets MaxCount field to given value.

### HasMaxCount

`func (o *CloudBackupFileListOpenApiVO) HasMaxCount() bool`

HasMaxCount returns a boolean if a field has been set.

### GetTotal

`func (o *CloudBackupFileListOpenApiVO) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *CloudBackupFileListOpenApiVO) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *CloudBackupFileListOpenApiVO) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *CloudBackupFileListOpenApiVO) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



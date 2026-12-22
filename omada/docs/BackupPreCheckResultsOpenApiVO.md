# BackupPreCheckResultsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckResults** | Pointer to **map[string]bool** | Backup pre-check results keyed by stable business identifiers. True means a prompt is required. | [optional] 

## Methods

### NewBackupPreCheckResultsOpenApiVO

`func NewBackupPreCheckResultsOpenApiVO() *BackupPreCheckResultsOpenApiVO`

NewBackupPreCheckResultsOpenApiVO instantiates a new BackupPreCheckResultsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupPreCheckResultsOpenApiVOWithDefaults

`func NewBackupPreCheckResultsOpenApiVOWithDefaults() *BackupPreCheckResultsOpenApiVO`

NewBackupPreCheckResultsOpenApiVOWithDefaults instantiates a new BackupPreCheckResultsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckResults

`func (o *BackupPreCheckResultsOpenApiVO) GetCheckResults() map[string]bool`

GetCheckResults returns the CheckResults field if non-nil, zero value otherwise.

### GetCheckResultsOk

`func (o *BackupPreCheckResultsOpenApiVO) GetCheckResultsOk() (*map[string]bool, bool)`

GetCheckResultsOk returns a tuple with the CheckResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckResults

`func (o *BackupPreCheckResultsOpenApiVO) SetCheckResults(v map[string]bool)`

SetCheckResults sets CheckResults field to given value.

### HasCheckResults

`func (o *BackupPreCheckResultsOpenApiVO) HasCheckResults() bool`

HasCheckResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



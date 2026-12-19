# BatchDeleteReportTabs

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TabIds** | **[]string** | IDs of the custom tabs to delete. Tab IDs can be obtained from the Get all tabs API. Default tabs cannot be deleted. | 

## Methods

### NewBatchDeleteReportTabs

`func NewBatchDeleteReportTabs(tabIds []string, ) *BatchDeleteReportTabs`

NewBatchDeleteReportTabs instantiates a new BatchDeleteReportTabs object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchDeleteReportTabsWithDefaults

`func NewBatchDeleteReportTabsWithDefaults() *BatchDeleteReportTabs`

NewBatchDeleteReportTabsWithDefaults instantiates a new BatchDeleteReportTabs object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTabIds

`func (o *BatchDeleteReportTabs) GetTabIds() []string`

GetTabIds returns the TabIds field if non-nil, zero value otherwise.

### GetTabIdsOk

`func (o *BatchDeleteReportTabs) GetTabIdsOk() (*[]string, bool)`

GetTabIdsOk returns a tuple with the TabIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTabIds

`func (o *BatchDeleteReportTabs) SetTabIds(v []string)`

SetTabIds sets TabIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



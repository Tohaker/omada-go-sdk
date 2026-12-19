# BatchDeleteInvitationVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **[]string** | Id of client to be deleted or excluded. | [optional] 
**SelectType** | Pointer to **string** | Batch Delete Type. Options: all | include | exclude. | [optional] 

## Methods

### NewBatchDeleteInvitationVO

`func NewBatchDeleteInvitationVO() *BatchDeleteInvitationVO`

NewBatchDeleteInvitationVO instantiates a new BatchDeleteInvitationVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchDeleteInvitationVOWithDefaults

`func NewBatchDeleteInvitationVOWithDefaults() *BatchDeleteInvitationVO`

NewBatchDeleteInvitationVOWithDefaults instantiates a new BatchDeleteInvitationVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *BatchDeleteInvitationVO) GetId() []string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BatchDeleteInvitationVO) GetIdOk() (*[]string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BatchDeleteInvitationVO) SetId(v []string)`

SetId sets Id field to given value.

### HasId

`func (o *BatchDeleteInvitationVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetSelectType

`func (o *BatchDeleteInvitationVO) GetSelectType() string`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *BatchDeleteInvitationVO) GetSelectTypeOk() (*string, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *BatchDeleteInvitationVO) SetSelectType(v string)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *BatchDeleteInvitationVO) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



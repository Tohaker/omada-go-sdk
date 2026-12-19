# InterfaceRelatedIdsRequestVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IdList** | [**[]InterfaceRelatedIdsVO**](InterfaceRelatedIdsVO.md) | List of interface IDs to query runtime information for. Each item must contain interfaceId and at least one of networkId or loopbackInterfaceId. | 

## Methods

### NewInterfaceRelatedIdsRequestVO

`func NewInterfaceRelatedIdsRequestVO(idList []InterfaceRelatedIdsVO, ) *InterfaceRelatedIdsRequestVO`

NewInterfaceRelatedIdsRequestVO instantiates a new InterfaceRelatedIdsRequestVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInterfaceRelatedIdsRequestVOWithDefaults

`func NewInterfaceRelatedIdsRequestVOWithDefaults() *InterfaceRelatedIdsRequestVO`

NewInterfaceRelatedIdsRequestVOWithDefaults instantiates a new InterfaceRelatedIdsRequestVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdList

`func (o *InterfaceRelatedIdsRequestVO) GetIdList() []InterfaceRelatedIdsVO`

GetIdList returns the IdList field if non-nil, zero value otherwise.

### GetIdListOk

`func (o *InterfaceRelatedIdsRequestVO) GetIdListOk() (*[]InterfaceRelatedIdsVO, bool)`

GetIdListOk returns a tuple with the IdList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdList

`func (o *InterfaceRelatedIdsRequestVO) SetIdList(v []InterfaceRelatedIdsVO)`

SetIdList sets IdList field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


